export namespace main {
	
	export class AppState {
	    domain: string;
	    proxy: string;
	    mode: string;
	    cookies: Record<string, string>;
	    download_path: string;
	    kindle: zlib.KindleConfig;
	    smtp_password: string;
	    account_email?: string;
	
	    static createFrom(source: any = {}) {
	        return new AppState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.domain = source["domain"];
	        this.proxy = source["proxy"];
	        this.mode = source["mode"];
	        this.cookies = source["cookies"];
	        this.download_path = source["download_path"];
	        this.kindle = this.convertValues(source["kindle"], zlib.KindleConfig);
	        this.smtp_password = source["smtp_password"];
	        this.account_email = source["account_email"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DomainProbeResult {
	    domain: string;
	    status: string;
	    http_status: number;
	    detail: string;
	    latency_ms: number;
	    is_selected: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DomainProbeResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.domain = source["domain"];
	        this.status = source["status"];
	        this.http_status = source["http_status"];
	        this.detail = source["detail"];
	        this.latency_ms = source["latency_ms"];
	        this.is_selected = source["is_selected"];
	    }
	}
	export class ProxyTestResult {
	    success: boolean;
	    latency_ms: number;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new ProxyTestResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.latency_ms = source["latency_ms"];
	        this.message = source["message"];
	    }
	}
	export class SessionStatus {
	    has_session: boolean;
	    domain: string;
	    proxy: string;
	    mode: string;
	
	    static createFrom(source: any = {}) {
	        return new SessionStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.has_session = source["has_session"];
	        this.domain = source["domain"];
	        this.proxy = source["proxy"];
	        this.mode = source["mode"];
	    }
	}
	export class UserProfile {
	    is_logged_in: boolean;
	    mode: string;
	    domain: string;
	    download_limit: zlib.DownloadLimit;
	    download_count: number;
	    account_email?: string;
	
	    static createFrom(source: any = {}) {
	        return new UserProfile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.is_logged_in = source["is_logged_in"];
	        this.mode = source["mode"];
	        this.domain = source["domain"];
	        this.download_limit = this.convertValues(source["download_limit"], zlib.DownloadLimit);
	        this.download_count = source["download_count"];
	        this.account_email = source["account_email"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace zlib {
	
	export class Book {
	    id: string;
	    hash?: string;
	    isbn?: string;
	    url: string;
	    cover?: string;
	    name: string;
	    authors?: string[];
	    publisher?: string;
	    year?: string;
	    language?: string;
	    extension?: string;
	    size?: string;
	    rating?: string;
	    quality?: string;
	    description?: string;
	    categories?: string;
	    edition?: string;
	    download_url?: string;
	
	    static createFrom(source: any = {}) {
	        return new Book(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.hash = source["hash"];
	        this.isbn = source["isbn"];
	        this.url = source["url"];
	        this.cover = source["cover"];
	        this.name = source["name"];
	        this.authors = source["authors"];
	        this.publisher = source["publisher"];
	        this.year = source["year"];
	        this.language = source["language"];
	        this.extension = source["extension"];
	        this.size = source["size"];
	        this.rating = source["rating"];
	        this.quality = source["quality"];
	        this.description = source["description"];
	        this.categories = source["categories"];
	        this.edition = source["edition"];
	        this.download_url = source["download_url"];
	    }
	}
	export class DownloadLimit {
	    daily_amount: number;
	    daily_allowed: number;
	    daily_remaining: number;
	    daily_reset: string;
	
	    static createFrom(source: any = {}) {
	        return new DownloadLimit(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.daily_amount = source["daily_amount"];
	        this.daily_allowed = source["daily_allowed"];
	        this.daily_remaining = source["daily_remaining"];
	        this.daily_reset = source["daily_reset"];
	    }
	}
	export class KindleConfig {
	    to: string;
	    from: string;
	    smtp_host: string;
	    smtp_port: number;
	
	    static createFrom(source: any = {}) {
	        return new KindleConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.to = source["to"];
	        this.from = source["from"];
	        this.smtp_host = source["smtp_host"];
	        this.smtp_port = source["smtp_port"];
	    }
	}
	export class SearchResult {
	    books: Book[];
	    page: number;
	    total_pages: number;
	
	    static createFrom(source: any = {}) {
	        return new SearchResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.books = this.convertValues(source["books"], Book);
	        this.page = source["page"];
	        this.total_pages = source["total_pages"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

