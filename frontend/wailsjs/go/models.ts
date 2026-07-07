export namespace main {
	
	export class BranchInfo {
	    name: string;
	    hash: string;
	    isDefault: boolean;
	    lastCommit: string;
	    subject: string;
	
	    static createFrom(source: any = {}) {
	        return new BranchInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.hash = source["hash"];
	        this.isDefault = source["isDefault"];
	        this.lastCommit = source["lastCommit"];
	        this.subject = source["subject"];
	    }
	}
	export class RepoRequest {
	    url: string;
	    authType: string;
	    username: string;
	    password: string;
	    keyPath: string;
	    keyData: string;
	    passphrase: string;
	    insecure: boolean;
	
	    static createFrom(source: any = {}) {
	        return new RepoRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.url = source["url"];
	        this.authType = source["authType"];
	        this.username = source["username"];
	        this.password = source["password"];
	        this.keyPath = source["keyPath"];
	        this.keyData = source["keyData"];
	        this.passphrase = source["passphrase"];
	        this.insecure = source["insecure"];
	    }
	}
	export class GraphRequest {
	    repo: RepoRequest;
	    branches: string[];
	    allPeriod: boolean;
	    from: string;
	    to: string;
	    orientation: string;
	    maxCommits: number;
	
	    static createFrom(source: any = {}) {
	        return new GraphRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.repo = this.convertValues(source["repo"], RepoRequest);
	        this.branches = source["branches"];
	        this.allPeriod = source["allPeriod"];
	        this.from = source["from"];
	        this.to = source["to"];
	        this.orientation = source["orientation"];
	        this.maxCommits = source["maxCommits"];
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
	export class GraphResult {
	    markdown: string;
	    commitCount: number;
	
	    static createFrom(source: any = {}) {
	        return new GraphResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.markdown = source["markdown"];
	        this.commitCount = source["commitCount"];
	    }
	}

}

