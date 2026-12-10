export namespace models {
	
	export class ModelInfo {
	    id: string;
	    name: string;
	    filename: string;
	    filepath: string;
	    size: number;
	    // Go type: time
	    modified: any;
	    is_download: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ModelInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.filename = source["filename"];
	        this.filepath = source["filepath"];
	        this.size = source["size"];
	        this.modified = this.convertValues(source["modified"], null);
	        this.is_download = source["is_download"];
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

	export class CatalogModel {
	    id: string;
	    name: string;
	    filename: string;
	    repo_url: string;
	    download_url: string;
	    is_default: boolean;
	    installed: boolean;

	    static createFrom(source: any = {}) {
	        return new CatalogModel(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.filename = source["filename"];
	        this.repo_url = source["repo_url"];
	        this.download_url = source["download_url"];
	        this.is_default = source["is_default"];
	        this.installed = source["installed"];
	    }
	}

}

export namespace updater {

	export class UpdateInfo {
	    currentVersion: string;
	    latestVersion: string;
	    updateAvailable: boolean;
	    releaseNotes: string;
	    releaseUrl: string;
	    assetName: string;
	    downloadUrl: string;
	    assetSize: number;

	    static createFrom(source: any = {}) {
	        return new UpdateInfo(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.currentVersion = source["currentVersion"];
	        this.latestVersion = source["latestVersion"];
	        this.updateAvailable = source["updateAvailable"];
	        this.releaseNotes = source["releaseNotes"];
	        this.releaseUrl = source["releaseUrl"];
	        this.assetName = source["assetName"];
	        this.downloadUrl = source["downloadUrl"];
	        this.assetSize = source["assetSize"];
	    }
	}

}
