package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/heartleo/zlib"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

type OriginalSession struct {
	Cookies map[string]string `json:"cookies"`
	Domain  string            `json:"domain"`
	Mode    string            `json:"mode,omitempty"`
}

type OriginalConfig struct {
	Theme          string `json:"theme,omitempty"`
	LastLoginEmail string `json:"last_login_email,omitempty"`
}

// AppState 持久化保存的用户配置
type AppState struct {
	Domain       string            `json:"domain"`
	Proxy        string            `json:"proxy"`
	Mode         string            `json:"mode"` // html 或 eapi
	Cookies      map[string]string `json:"cookies"`
	DownloadPath string            `json:"download_path"`
	Kindle       zlib.KindleConfig `json:"kindle"`
	SMTPPassword string            `json:"smtp_password"`
	AccountEmail string            `json:"account_email,omitempty"`
}

// SessionStatus 检查本地凭据状态
type SessionStatus struct {
	HasSession bool   `json:"has_session"`
	Domain     string `json:"domain"`
	Proxy      string `json:"proxy"`
	Mode       string `json:"mode"`
}

// DomainProbeResult 前端展示的测速结果 (等同于 zlib doctor [--eapi])
type DomainProbeResult struct {
	Domain     string `json:"domain"`
	Status     string `json:"status"` // healthy, challenged, diamwall_blocked, http_error, etc.
	HTTPStatus int    `json:"http_status"`
	Detail     string `json:"detail"`
	LatencyMs  int64  `json:"latency_ms"`
	IsSelected bool   `json:"is_selected"`
}

// ProxyTestResult 代理联通性测试结果
type ProxyTestResult struct {
	Success   bool   `json:"success"`
	LatencyMs int64  `json:"latency_ms"`
	Message   string `json:"message"`
}

// DownloadProgressInfo 广播给前端的进度信息
type DownloadProgressInfo struct {
	ID         string  `json:"id"`
	BookName   string  `json:"book_name"`
	Written    int64   `json:"written"`
	Total      int64   `json:"total"`
	Percentage float64 `json:"percentage"`
	SpeedStr   string  `json:"speed_str"`
	Status     string  `json:"status"` // downloading, completed, error, cancelled
	FilePath   string  `json:"file_path,omitempty"`
	Error      string  `json:"error,omitempty"`
}

type UserProfile struct {
	IsLoggedIn    bool               `json:"is_logged_in"`
	Mode          string             `json:"mode"`
	Domain        string             `json:"domain"`
	DownloadLimit zlib.DownloadLimit `json:"download_limit"`
	DownloadCount int                `json:"download_count"`
	AccountEmail  string             `json:"account_email,omitempty"`
}

type App struct {
	ctx           context.Context
	client        *zlib.Client
	state         AppState
	mu            sync.Mutex
	downloadCancels sync.Map // map[string]context.CancelFunc
}

func NewApp() *App {
	app := &App{
		client: zlib.NewClient(),
	}
	app.loadState()
	return app
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.applyState()
}

func (a *App) applyState() {
	if a.state.Proxy != "" {
		_ = os.Setenv("ZLIB_PROXY", a.state.Proxy)
		a.client = zlib.NewClient(zlib.WithProxy(a.state.Proxy))
	}
	if a.state.Domain != "" {
		a.client.SetDomain(a.state.Domain)
	}
	if a.state.Mode == "eapi" {
		a.client.SetMode(zlib.ClientModeEAPI)
	}
	if len(a.state.Cookies) > 0 {
		a.client.SetCookies(a.state.Cookies)
	}
}

// CheckSessionStatus 检查是否存在原版 session.json 或 .env 凭据
func (a *App) CheckSessionStatus() SessionStatus {
	home, _ := os.UserHomeDir()
	sessionFile := filepath.Join(home, ".config", "zlib", "session.json")
	envFile := filepath.Join(home, ".config", "zlib", ".env")

	hasSession := false
	if _, err := os.Stat(sessionFile); err == nil {
		hasSession = true
	} else if _, err := os.Stat(envFile); err == nil {
		hasSession = true
	} else if len(a.state.Cookies) > 0 {
		hasSession = true
	}

	return SessionStatus{
		HasSession: hasSession,
		Domain:     a.state.Domain,
		Proxy:      a.state.Proxy,
		Mode:       a.state.Mode,
	}
}

func (a *App) loadState() {
	a.state = AppState{
		Domain:       zlib.DefaultEAPIDomain,
		Mode:         "eapi",
		Cookies:      make(map[string]string),
		DownloadPath: defaultDownloadsDir(),
	}

	home, _ := os.UserHomeDir()

	// 1. 尝试从原版 session.json 读取
	sessPath := filepath.Join(home, ".config", "zlib", "session.json")
	if data, err := os.ReadFile(sessPath); err == nil {
		var sess OriginalSession
		if err := json.Unmarshal(data, &sess); err == nil {
			if len(sess.Cookies) > 0 {
				a.state.Cookies = sess.Cookies
			}
			if sess.Domain != "" {
				a.state.Domain = sess.Domain
			}
			if sess.Mode != "" {
				a.state.Mode = sess.Mode
			}
		}
	}

	// 2. 读取原版 ~/.config/zlib/.env
	envPath := filepath.Join(home, ".config", "zlib", ".env")
	if data, err := os.ReadFile(envPath); err == nil {
		lines := strings.Split(string(data), "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "ZLIB_DOMAIN=") {
				d := strings.TrimPrefix(line, "ZLIB_DOMAIN=")
				if d != "" {
					a.state.Domain = strings.Trim(d, `"' `)
				}
			} else if strings.HasPrefix(line, "ZLIB_PROXY=") {
				p := strings.TrimPrefix(line, "ZLIB_PROXY=")
				if p != "" {
					a.state.Proxy = strings.Trim(p, `"' `)
				}
			} else if strings.HasPrefix(line, "ZLIB_SMTP_PWD=") {
				pwd := strings.TrimPrefix(line, "ZLIB_SMTP_PWD=")
				a.state.SMTPPassword = strings.Trim(pwd, `"' `)
			}
		}
	}

	// 3. 读取原版 kindle.json
	kindlePath := filepath.Join(home, ".config", "zlib", "kindle.json")
	if data, err := os.ReadFile(kindlePath); err == nil {
		_ = json.Unmarshal(data, &a.state.Kindle)
	}

	// 4. 兜底应用专属配置
	guiConfig := filepath.Join(home, ".zlib-gui", "config.json")
	if data, err := os.ReadFile(guiConfig); err == nil {
		_ = json.Unmarshal(data, &a.state)
	}

	if a.state.AccountEmail == "" {
		a.state.AccountEmail = a.rememberedLoginEmail()
	}

	if a.state.Domain == "" || strings.Contains(a.state.Domain, "z-lib.sk") {
		a.state.Domain = zlib.DefaultEAPIDomain
	}
	if a.state.DownloadPath == "" {
		a.state.DownloadPath = defaultDownloadsDir()
	}
}

func (a *App) saveState() error {
	home, _ := os.UserHomeDir()
	_ = os.MkdirAll(filepath.Join(home, ".config", "zlib"), 0755)
	_ = os.MkdirAll(filepath.Join(home, ".zlib-gui"), 0755)

	// 1. 同步保存到原版 session.json
	sess := OriginalSession{
		Cookies: a.state.Cookies,
		Domain:  a.state.Domain,
		Mode:    a.state.Mode,
	}
	if data, err := json.MarshalIndent(sess, "", "  "); err == nil {
		_ = os.WriteFile(filepath.Join(home, ".config", "zlib", "session.json"), data, 0600)
	}

	// 2. 同步保存到原版 .env
	envPath := filepath.Join(home, ".config", "zlib", ".env")
	envContent := fmt.Sprintf("ZLIB_DOMAIN=%s\nZLIB_PROXY=%s\n", a.state.Domain, a.state.Proxy)
	if a.state.SMTPPassword != "" {
		envContent += fmt.Sprintf("ZLIB_SMTP_PWD=%s\n", a.state.SMTPPassword)
	}
	_ = os.WriteFile(envPath, []byte(envContent), 0644)

	// 3. 同步保存到原版 kindle.json
	if a.state.Kindle.To != "" {
		if kData, err := json.MarshalIndent(a.state.Kindle, "", "  "); err == nil {
			_ = os.WriteFile(filepath.Join(home, ".config", "zlib", "kindle.json"), kData, 0600)
		}
	}

	// 4. 保存 GUI 配置
	data, _ := json.MarshalIndent(a.state, "", "  ")
	_ = os.WriteFile(filepath.Join(home, ".zlib-gui", "config.json"), data, 0644)

	return nil
}

func defaultDownloadsDir() string {
	exePath, err := os.Executable()
	if err == nil {
		booksDir := filepath.Join(filepath.Dir(exePath), "books")
		_ = os.MkdirAll(booksDir, 0755)
		return booksDir
	}
	cwd, err := os.Getwd()
	if err == nil {
		booksDir := filepath.Join(cwd, "books")
		_ = os.MkdirAll(booksDir, 0755)
		return booksDir
	}
	return "./books"
}

// --- 1. 节点测速与 doctor 探测 (支持深度的 --eapi 与普通首页检测) ---

// ProbeDomains 测速。deepEAPI=true 等同于 zlib doctor --eapi；false 检查首页
func (a *App) ProbeDomains(deepEAPI bool) []DomainProbeResult {
	domains := zlib.KnownDomains()
	results := make([]DomainProbeResult, len(domains))
	var wg sync.WaitGroup

	type probed struct {
		idx     int
		res     DomainProbeResult
		latency int64
	}
	probeChan := make(chan probed, len(domains))

	for i, d := range domains {
		wg.Add(1)
		go func(index int, domain string) {
			defer wg.Done()
			start := time.Now()
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()

			opts := zlib.DomainProbeOptions{
				ProxyURL: a.state.Proxy,
			}
			if deepEAPI {
				opts.Path = "/eapi/info/domains"
			}

			check := zlib.ProbeDomainWithOptions(ctx, domain, opts)
			latency := time.Since(start).Milliseconds()

			detail := check.Detail
			if detail == "" && check.FinalURL != "" && check.FinalURL != check.Domain {
				detail = check.FinalURL
			}

			probeChan <- probed{
				idx:     index,
				latency: latency,
				res: DomainProbeResult{
					Domain:     check.Domain,
					Status:     string(check.Status),
					HTTPStatus: check.HTTPStatus,
					Detail:     detail,
					LatencyMs:  latency,
				},
			}
		}(i, d)
	}

	wg.Wait()
	close(probeChan)

	var validProbes []probed
	for p := range probeChan {
		results[p.idx] = p.res
		if p.res.Status == string(zlib.DomainStatusHealthy) || p.res.Status == string(zlib.DomainStatusChallenged) {
			validProbes = append(validProbes, p)
		}
	}

	// 自动选取最低延迟的有效节点
	if len(validProbes) > 0 {
		sort.Slice(validProbes, func(i, j int) bool {
			return validProbes[i].latency < validProbes[j].latency
		})
		bestDomain := validProbes[0].res.Domain
		a.SetDomain(bestDomain)

		for i := range results {
			if results[i].Domain == bestDomain {
				results[i].IsSelected = true
			}
		}
	} else if a.state.Domain != "" {
		for i := range results {
			if results[i].Domain == a.state.Domain {
				results[i].IsSelected = true
			}
		}
	}

	return results
}

// TestProxy 测试代理连通性并返回真连接延迟
func (a *App) TestProxy(proxyURL string) ProxyTestResult {
	proxyURL = strings.TrimSpace(proxyURL)
	if proxyURL == "" {
		return ProxyTestResult{Success: false, Message: "代理地址不能为空"}
	}

	u, err := url.Parse(proxyURL)
	if err != nil {
		return ProxyTestResult{Success: false, Message: "代理地址格式错误: " + err.Error()}
	}

	transport := &http.Transport{
		Proxy:           http.ProxyURL(u),
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	client := &http.Client{
		Transport: transport,
		Timeout:   6 * time.Second,
	}

	start := time.Now()
	testURL := "https://www.google.com/generate_204"
	req, err := http.NewRequest("GET", testURL, nil)
	if err != nil {
		return ProxyTestResult{Success: false, Message: err.Error()}
	}

	resp, err := client.Do(req)
	latency := time.Since(start).Milliseconds()
	if err != nil {
		return ProxyTestResult{
			Success:   false,
			LatencyMs: latency,
			Message:   fmt.Sprintf("代理无法联通: %v，请更换代理", err),
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode == 204 || resp.StatusCode == 200 {
		return ProxyTestResult{
			Success:   true,
			LatencyMs: latency,
			Message:   fmt.Sprintf("代理联通成功！延迟: %d ms", latency),
		}
	}

	return ProxyTestResult{
		Success:   false,
		LatencyMs: latency,
		Message:   fmt.Sprintf("测试端点返回非预期状态码: %d", resp.StatusCode),
	}
}

// SetDomain 手动或自动切换主域名
func (a *App) SetDomain(domain string) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.state.Domain = domain
	a.client.SetDomain(domain)
	_ = a.saveState()
	return a.state.Domain
}

// SetProxy 设置网络代理
func (a *App) SetProxy(proxy string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.state.Proxy = strings.TrimSpace(proxy)
	_ = os.Setenv("ZLIB_PROXY", a.state.Proxy)

	opts := []zlib.ClientOption{}
	if a.state.Proxy != "" {
		opts = append(opts, zlib.WithProxy(a.state.Proxy))
	}
	if a.state.Domain != "" {
		opts = append(opts, zlib.WithDomain(a.state.Domain))
	}
	a.client = zlib.NewClient(opts...)
	if a.state.Mode == "eapi" {
		a.client.SetMode(zlib.ClientModeEAPI)
	}
	if len(a.state.Cookies) > 0 {
		a.client.SetCookies(a.state.Cookies)
	}
	return a.saveState()
}

func (a *App) GetConfig() AppState {
	return a.state
}

func (a *App) SetDownloadPath(path string) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.state.DownloadPath = path
	_ = a.saveState()
	return path
}

func (a *App) ChooseDirectory() (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("context not ready")
	}
	dir, err := wailsRuntime.OpenDirectoryDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title:            "选择书籍下载目录",
		DefaultDirectory: a.state.DownloadPath,
	})
	if err != nil {
		return "", err
	}
	if dir != "" {
		a.SetDownloadPath(dir)
	}
	return dir, nil
}

// SaveKindleConfig 保存 Kindle 配置与 SMTP 密码
func (a *App) SaveKindleConfig(cfg zlib.KindleConfig, smtpPassword string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.state.Kindle = cfg
	if smtpPassword != "" {
		a.state.SMTPPassword = smtpPassword
	}
	return a.saveState()
}

// SendBookToKindle 投递图书到 Kindle
func (a *App) SendBookToKindle(filePath string) error {
	if filePath == "" {
		return fmt.Errorf("文件路径不能为空")
	}
	if _, err := os.Stat(filePath); err != nil {
		return fmt.Errorf("文件不存在: %w", err)
	}
	return zlib.SendToKindle(filePath, a.state.Kindle, a.state.SMTPPassword)
}

// --- 2. 身份认证与 Session ---

// Login 标准化错误信息并记录成功登录邮箱
func (a *App) Login(email, password string) (*UserProfile, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	domain := a.state.Domain
	if domain == "" || strings.Contains(domain, "z-lib.sk") {
		domain = zlib.DefaultEAPIDomain
		a.state.Domain = domain
		a.client.SetDomain(domain)
	}

	a.client.SetMode(zlib.ClientModeEAPI)
	err := a.client.LoginEAPI(email, password)
	if err == nil {
		a.state.Mode = "eapi"
		a.state.Cookies = a.client.Cookies()
		a.rememberLoginEmail(email)
		_ = a.saveState()
		return a.getProfileLocked()
	}

	// 标准化登录错误展示 (对齐 README Authorization failed 排查说明)
	errStr := err.Error()
	if strings.Contains(errStr, "Incorrect email or password") {
		return nil, fmt.Errorf("邮箱或密码错误，请检查输入")
	} else if strings.Contains(errStr, "Authorization failed") {
		return nil, fmt.Errorf("EAPI 接口鉴权失败 (Authorization failed)，已尝试回退 HTML 登录，请确认账号权限或尝试使用浏览器 Cookie 导入")
	}

	// 尝试 Web HTML 模式兜底
	a.client.SetMode(zlib.ClientModeHTML)
	err = a.client.Login(email, password)
	if err != nil {
		if strings.Contains(err.Error(), "Incorrect") {
			return nil, fmt.Errorf("邮箱或密码错误，请检查输入")
		}
		return nil, fmt.Errorf("登录失败: %v", err)
	}

	a.state.Mode = "html"
	a.state.Cookies = a.client.Cookies()
	a.rememberLoginEmail(email)
	_ = a.saveState()

	return a.getProfileLocked()
}

func (a *App) rememberLoginEmail(email string) {
	a.state.AccountEmail = email
	home, _ := os.UserHomeDir()
	cfgPath := filepath.Join(home, ".config", "zlib", "config.json")
	var cfg OriginalConfig
	if data, err := os.ReadFile(cfgPath); err == nil {
		_ = json.Unmarshal(data, &cfg)
	}
	cfg.LastLoginEmail = email
	if data, err := json.MarshalIndent(cfg, "", "  "); err == nil {
		_ = os.WriteFile(cfgPath, data, 0600)
	}
}

func (a *App) rememberedLoginEmail() string {
	if a.state.AccountEmail != "" {
		return a.state.AccountEmail
	}
	home, _ := os.UserHomeDir()
	cfgPath := filepath.Join(home, ".config", "zlib", "config.json")
	var cfg OriginalConfig
	if data, err := os.ReadFile(cfgPath); err == nil {
		_ = json.Unmarshal(data, &cfg)
		return cfg.LastLoginEmail
	}
	return ""
}

func (a *App) ImportCookies(cookies map[string]string) (*UserProfile, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.client.SetCookies(cookies)
	a.state.Cookies = cookies
	_ = a.saveState()

	return a.getProfileLocked()
}

func (a *App) Logout() {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.client.Logout()
	a.state.Cookies = make(map[string]string)
	a.state.AccountEmail = ""
	_ = a.saveState()
}

func (a *App) GetProfile() (*UserProfile, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.getProfileLocked()
}

func (a *App) getProfileLocked() (*UserProfile, error) {
	email := a.rememberedLoginEmail()

	profile := &UserProfile{
		IsLoggedIn:   false,
		Mode:         string(a.client.Mode()),
		Domain:       a.client.Domain(),
		AccountEmail: email,
	}

	info, err := a.client.GetUserProfile()
	if err == nil {
		profile.IsLoggedIn = true
		profile.DownloadLimit = info.Limits
		if info.Email != "" {
			profile.AccountEmail = info.Email
			a.state.AccountEmail = info.Email
			a.rememberLoginEmail(info.Email)
		} else if info.Name != "" && profile.AccountEmail == "" {
			profile.AccountEmail = info.Name
		}
	} else {
		limits, lErr := a.client.GetLimits()
		if lErr == nil {
			profile.IsLoggedIn = true
			profile.DownloadLimit = limits
		}
	}

	return profile, nil
}

// --- 3. 书籍搜索与详情 ---

func (a *App) SearchBook(query string, page int, count int, exact bool, fromYear int, toYear int, extension string, language string) (zlib.SearchResult, error) {
	if count <= 0 {
		count = 20
	}
	if page <= 0 {
		page = 1
	}

	opts := &zlib.SearchOptions{
		Exact:    exact,
		FromYear: fromYear,
		ToYear:   toYear,
	}

	if extension != "" && extension != "ALL" {
		opts.Extensions = []zlib.Extension{zlib.Extension(extension)}
	}
	if language != "" && language != "ALL" {
		opts.Languages = []zlib.Language{zlib.Language(language)}
	}

	return a.client.Search(query, page, count, opts)
}

func (a *App) GetBookDetails(book zlib.Book) (zlib.Book, error) {
	if book.ID == "" {
		return book, nil
	}
	ref := book.ID
	if book.Hash != "" {
		ref = book.ID + ":" + book.Hash
	}
	detail, err := a.client.FetchBook(ref)
	if err != nil {
		if book.DownloadURL != "" {
			return book, nil
		}
		return book, err
	}
	if detail.DownloadURL != "" {
		book.DownloadURL = detail.DownloadURL
	}
	if detail.Description != "" {
		book.Description = detail.Description
	}
	if detail.Publisher != "" {
		book.Publisher = detail.Publisher
	}
	if detail.Categories != "" {
		book.Categories = detail.Categories
	}
	if detail.Rating != "" {
		book.Rating = detail.Rating
	}
	return book, nil
}

// --- 4. 下载任务管理 (支持取消、打开文件、打开所在文件夹) ---

// CancelDownload 取消进行中的下载
func (a *App) CancelDownload(taskID string) {
	if cancel, ok := a.downloadCancels.Load(taskID); ok {
		if c, ok := cancel.(context.CancelFunc); ok {
			c()
		}
		a.downloadCancels.Delete(taskID)
	}
}

// OpenFile 打开已下载的书籍文件
func (a *App) OpenFile(filePath string) error {
	if filePath == "" {
		return fmt.Errorf("文件路径为空")
	}
	switch runtime.GOOS {
	case "windows":
		return exec.Command("cmd", "/c", "start", "", filePath).Start()
	case "darwin":
		return exec.Command("open", filePath).Start()
	default:
		return exec.Command("xdg-open", filePath).Start()
	}
}

// OpenFolder 打开下载目录或选中文件所在目录
func (a *App) OpenFolder(filePath string) error {
	dir := filePath
	if fi, err := os.Stat(filePath); err == nil && !fi.IsDir() {
		dir = filepath.Dir(filePath)
	}
	if dir == "" {
		dir = a.state.DownloadPath
	}
	switch runtime.GOOS {
	case "windows":
		// Windows: 若文件存在，调用 explorer /select, 高亮文件；否则直接打开目录
		if _, err := os.Stat(filePath); err == nil {
			return exec.Command("cmd", "/c", "start", "", "explorer", fmt.Sprintf("/select,%s", filePath)).Start()
		}
		return exec.Command("cmd", "/c", "start", "", dir).Start()
	case "darwin":
		return exec.Command("open", dir).Start()
	default:
		return exec.Command("xdg-open", dir).Start()
	}
}

// DownloadBook 开始下载任务并在后台通过 Wails Events 广播进度
func (a *App) DownloadBook(taskID string, bookName string, bookID string, bookHash string, downloadURL string) (string, error) {
	if a.state.DownloadPath == "" {
		a.state.DownloadPath = defaultDownloadsDir()
	}
	_ = os.MkdirAll(a.state.DownloadPath, 0755)

	ctx, cancel := context.WithCancel(context.Background())
	a.downloadCancels.Store(taskID, cancel)

	go func() {
		defer a.downloadCancels.Delete(taskID)

		var lastWritten int64
		var lastTime = time.Now()

		if downloadURL == "" {
			ref := bookID
			if bookHash != "" {
				ref = bookID + ":" + bookHash
			}
			detail, err := a.client.FetchBook(ref)
			if err == nil && detail.DownloadURL != "" {
				downloadURL = detail.DownloadURL
			}
		}

		if downloadURL == "" {
			info := DownloadProgressInfo{
				ID:       taskID,
				BookName: bookName,
				Status:   "error",
				Error:    "未获取到书籍有效下载链接",
			}
			if a.ctx != nil {
				wailsRuntime.EventsEmit(a.ctx, "download_progress", info)
			}
			return
		}

		currentSpeed := "-- KB/s"
		progressFn := func(written, total int64) {
			now := time.Now()
			elapsed := now.Sub(lastTime).Seconds()
			if elapsed >= 0.3 {
				bytesPerSec := float64(written-lastWritten) / elapsed
				if bytesPerSec >= 1024*1024 {
					currentSpeed = fmt.Sprintf("%.2f MB/s", bytesPerSec/(1024*1024))
				} else if bytesPerSec > 0 {
					currentSpeed = fmt.Sprintf("%.1f KB/s", bytesPerSec/1024)
				} else {
					currentSpeed = "0.0 KB/s"
				}
				lastWritten = written
				lastTime = now
			}

			percentage := float64(0)
			if total > 0 {
				percentage = float64(written) / float64(total) * 100
			}

			info := DownloadProgressInfo{
				ID:         taskID,
				BookName:   bookName,
				Written:    written,
				Total:      total,
				Percentage: percentage,
				SpeedStr:   currentSpeed,
				Status:     "downloading",
			}
			if a.ctx != nil {
				wailsRuntime.EventsEmit(a.ctx, "download_progress", info)
			}
		}

		res, err := a.client.DownloadWithContext(ctx, downloadURL, a.state.DownloadPath, progressFn)
		if err != nil {
			status := "error"
			errMsg := err.Error()
			if strings.Contains(errMsg, "context canceled") {
				status = "cancelled"
				errMsg = "用户已取消下载"
			}
			info := DownloadProgressInfo{
				ID:       taskID,
				BookName: bookName,
				Status:   status,
				Error:    errMsg,
			}
			if a.ctx != nil {
				wailsRuntime.EventsEmit(a.ctx, "download_progress", info)
			}
			return
		}

		info := DownloadProgressInfo{
			ID:         taskID,
			BookName:   bookName,
			Status:     "completed",
			Percentage: 100,
			FilePath:   res.FilePath,
			Written:    res.Size,
			Total:      res.Size,
		}
		if a.ctx != nil {
			wailsRuntime.EventsEmit(a.ctx, "download_progress", info)
			// 下载成功后自动触发刷新 profile 额度事件
			wailsRuntime.EventsEmit(a.ctx, "profile_updated", nil)
		}
	}()

	return taskID, nil
}
