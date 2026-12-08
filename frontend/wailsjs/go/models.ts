export namespace main {
	
	export class Status {
	    running: boolean;
	    port: number;
	    shareDir: string;
	    authEnabled: boolean;
	    uploadEnabled: boolean;
	    token: string;
	    ips: string[];
	    urls: string[];
	
	    static createFrom(source: any = {}) {
	        return new Status(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.running = source["running"];
	        this.port = source["port"];
	        this.shareDir = source["shareDir"];
	        this.authEnabled = source["authEnabled"];
	        this.uploadEnabled = source["uploadEnabled"];
	        this.token = source["token"];
	        this.ips = source["ips"];
	        this.urls = source["urls"];
	    }
	}

}

export namespace share {
	
	export class Config {
	    port: number;
	    shareDir: string;
	    authEnabled: boolean;
	    uploadEnabled: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.port = source["port"];
	        this.shareDir = source["shareDir"];
	        this.authEnabled = source["authEnabled"];
	        this.uploadEnabled = source["uploadEnabled"];
	    }
	}
	export class Entry {
	    name: string;
	    path: string;
	    isDir: boolean;
	    size: number;
	    // Go type: time
	    modTime: any;
	
	    static createFrom(source: any = {}) {
	        return new Entry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.isDir = source["isDir"];
	        this.size = source["size"];
	        this.modTime = this.convertValues(source["modTime"], null);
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

