export namespace application {
	
	export class BlingConfigRequest {
	    client_id: string;
	    redirect_uri: string;
	    client_secret: string;
	
	    static createFrom(source: any = {}) {
	        return new BlingConfigRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.client_id = source["client_id"];
	        this.redirect_uri = source["redirect_uri"];
	        this.client_secret = source["client_secret"];
	    }
	}
	export class BlingConfigResponse {
	    client_id?: string;
	    redirect_uri?: string;
	    secret_configured: boolean;
	    status?: string;
	    error_code?: string;
	    message?: string;
	
	    static createFrom(source: any = {}) {
	        return new BlingConfigResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.client_id = source["client_id"];
	        this.redirect_uri = source["redirect_uri"];
	        this.secret_configured = source["secret_configured"];
	        this.status = source["status"];
	        this.error_code = source["error_code"];
	        this.message = source["message"];
	    }
	}
	export class BlingOAuthDisconnectResponse {
	    status?: string;
	    error_code?: string;
	    message?: string;
	
	    static createFrom(source: any = {}) {
	        return new BlingOAuthDisconnectResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = source["status"];
	        this.error_code = source["error_code"];
	        this.message = source["message"];
	    }
	}
	export class BlingOAuthStartResponse {
	    session_id?: string;
	    authorization_url?: string;
	    status?: string;
	    error_code?: string;
	    message?: string;
	
	    static createFrom(source: any = {}) {
	        return new BlingOAuthStartResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.session_id = source["session_id"];
	        this.authorization_url = source["authorization_url"];
	        this.status = source["status"];
	        this.error_code = source["error_code"];
	        this.message = source["message"];
	    }
	}
	export class BlingOAuthStatusResponse {
	    session_id?: string;
	    status?: string;
	    error_code?: string;
	    message?: string;
	
	    static createFrom(source: any = {}) {
	        return new BlingOAuthStatusResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.session_id = source["session_id"];
	        this.status = source["status"];
	        this.error_code = source["error_code"];
	        this.message = source["message"];
	    }
	}
	export class BlingOAuthTestResponse {
	    status?: string;
	    page_record_count: number;
	    error_code?: string;
	    message?: string;
	
	    static createFrom(source: any = {}) {
	        return new BlingOAuthTestResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = source["status"];
	        this.page_record_count = source["page_record_count"];
	        this.error_code = source["error_code"];
	        this.message = source["message"];
	    }
	}
	export class BlingReceiptImportFile {
	    name: string;
	    sha256: string;
	    receipt_count: number;
	    error_count: number;
	
	    static createFrom(source: any = {}) {
	        return new BlingReceiptImportFile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.sha256 = source["sha256"];
	        this.receipt_count = source["receipt_count"];
	        this.error_count = source["error_count"];
	    }
	}
	export class BlingReceiptImportIssue {
	    file: string;
	    line: number;
	    code: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new BlingReceiptImportIssue(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.file = source["file"];
	        this.line = source["line"];
	        this.code = source["code"];
	        this.message = source["message"];
	    }
	}
	export class BlingReceiptImportPreview {
	    files: BlingReceiptImportFile[];
	    file_count: number;
	    receipt_count: number;
	    error_count: number;
	    ignored_count: number;
	    issues?: BlingReceiptImportIssue[];
	    error_code?: string;
	    message?: string;
	
	    static createFrom(source: any = {}) {
	        return new BlingReceiptImportPreview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.files = this.convertValues(source["files"], BlingReceiptImportFile);
	        this.file_count = source["file_count"];
	        this.receipt_count = source["receipt_count"];
	        this.error_count = source["error_count"];
	        this.ignored_count = source["ignored_count"];
	        this.issues = this.convertValues(source["issues"], BlingReceiptImportIssue);
	        this.error_code = source["error_code"];
	        this.message = source["message"];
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
	export class BlingReceiptImportResult {
	    batch_id?: string;
	    status?: string;
	    records_read: number;
	    records_created: number;
	    records_updated: number;
	    records_failed: number;
	    ignored_count: number;
	    error_code?: string;
	    message?: string;
	
	    static createFrom(source: any = {}) {
	        return new BlingReceiptImportResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.batch_id = source["batch_id"];
	        this.status = source["status"];
	        this.records_read = source["records_read"];
	        this.records_created = source["records_created"];
	        this.records_updated = source["records_updated"];
	        this.records_failed = source["records_failed"];
	        this.ignored_count = source["ignored_count"];
	        this.error_code = source["error_code"];
	        this.message = source["message"];
	    }
	}
	export class BlingSyncRequest {
	    full_refresh?: boolean;
	    receivables_refresh?: boolean;
	    page?: number;
	    limit?: number;
	    due_date_from?: string;
	    due_date_to?: string;
	    received_date_from?: string;
	    received_date_to?: string;
	    payment_date_from?: string;
	    payment_date_to?: string;
	    status?: string;
	
	    static createFrom(source: any = {}) {
	        return new BlingSyncRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.full_refresh = source["full_refresh"];
	        this.receivables_refresh = source["receivables_refresh"];
	        this.page = source["page"];
	        this.limit = source["limit"];
	        this.due_date_from = source["due_date_from"];
	        this.due_date_to = source["due_date_to"];
	        this.received_date_from = source["received_date_from"];
	        this.received_date_to = source["received_date_to"];
	        this.payment_date_from = source["payment_date_from"];
	        this.payment_date_to = source["payment_date_to"];
	        this.status = source["status"];
	    }
	}
	export class BlingSyncResourceResult {
	    status?: string;
	    batch_id?: string;
	    pages_read: number;
	    records_read: number;
	
	    static createFrom(source: any = {}) {
	        return new BlingSyncResourceResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = source["status"];
	        this.batch_id = source["batch_id"];
	        this.pages_read = source["pages_read"];
	        this.records_read = source["records_read"];
	    }
	}
	export class BlingSyncResponse {
	    status?: string;
	    receivables: BlingSyncResourceResult;
	    payables: BlingSyncResourceResult;
	    error_code?: string;
	    message?: string;
	
	    static createFrom(source: any = {}) {
	        return new BlingSyncResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = source["status"];
	        this.receivables = this.convertValues(source["receivables"], BlingSyncResourceResult);
	        this.payables = this.convertValues(source["payables"], BlingSyncResourceResult);
	        this.error_code = source["error_code"];
	        this.message = source["message"];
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
	export class DashboardBankBalance {
	    account: string;
	    value: string;
	
	    static createFrom(source: any = {}) {
	        return new DashboardBankBalance(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.account = source["account"];
	        this.value = source["value"];
	    }
	}
	export class DashboardMinimumBalance {
	    balance: DashboardMetric;
	    date?: string;
	    headroom: DashboardMetric;
	
	    static createFrom(source: any = {}) {
	        return new DashboardMinimumBalance(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.balance = this.convertValues(source["balance"], DashboardMetric);
	        this.date = source["date"];
	        this.headroom = this.convertValues(source["headroom"], DashboardMetric);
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
	export class DashboardCashFlowPeriod {
	    from: string;
	    through: string;
	    inflows: DashboardMetric;
	    outflows: DashboardMetric;
	    opening_balance?: DashboardMetric;
	    balance_adjustments?: DashboardMetric;
	    closing_balance?: DashboardMetric;
	
	    static createFrom(source: any = {}) {
	        return new DashboardCashFlowPeriod(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.from = source["from"];
	        this.through = source["through"];
	        this.inflows = this.convertValues(source["inflows"], DashboardMetric);
	        this.outflows = this.convertValues(source["outflows"], DashboardMetric);
	        this.opening_balance = this.convertValues(source["opening_balance"], DashboardMetric);
	        this.balance_adjustments = this.convertValues(source["balance_adjustments"], DashboardMetric);
	        this.closing_balance = this.convertValues(source["closing_balance"], DashboardMetric);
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
	export class DashboardCashFlowDay {
	    date: string;
	    inflows: DashboardMetric;
	    outflows: DashboardMetric;
	
	    static createFrom(source: any = {}) {
	        return new DashboardCashFlowDay(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.inflows = this.convertValues(source["inflows"], DashboardMetric);
	        this.outflows = this.convertValues(source["outflows"], DashboardMetric);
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
	export class DashboardMetric {
	    value?: string;
	    count?: number;
	    state: string;
	    source_system?: string;
	
	    static createFrom(source: any = {}) {
	        return new DashboardMetric(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.value = source["value"];
	        this.count = source["count"];
	        this.state = source["state"];
	        this.source_system = source["source_system"];
	    }
	}
	export class DashboardCashFlow {
	    inflows_next_30_days: DashboardMetric;
	    outflows_next_30_days: DashboardMetric;
	    inflows_next_60_days: DashboardMetric;
	    outflows_next_60_days: DashboardMetric;
	    days?: DashboardCashFlowDay[];
	    periods?: DashboardCashFlowPeriod[];
	    critical_week?: DashboardCashFlowPeriod;
	    minimum_balance_30_days?: DashboardMinimumBalance;
	    minimum_balance_60_days?: DashboardMinimumBalance;
	
	    static createFrom(source: any = {}) {
	        return new DashboardCashFlow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.inflows_next_30_days = this.convertValues(source["inflows_next_30_days"], DashboardMetric);
	        this.outflows_next_30_days = this.convertValues(source["outflows_next_30_days"], DashboardMetric);
	        this.inflows_next_60_days = this.convertValues(source["inflows_next_60_days"], DashboardMetric);
	        this.outflows_next_60_days = this.convertValues(source["outflows_next_60_days"], DashboardMetric);
	        this.days = this.convertValues(source["days"], DashboardCashFlowDay);
	        this.periods = this.convertValues(source["periods"], DashboardCashFlowPeriod);
	        this.critical_week = this.convertValues(source["critical_week"], DashboardCashFlowPeriod);
	        this.minimum_balance_30_days = this.convertValues(source["minimum_balance_30_days"], DashboardMinimumBalance);
	        this.minimum_balance_60_days = this.convertValues(source["minimum_balance_60_days"], DashboardMinimumBalance);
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
	
	
	
	
	export class DashboardPayableRow {
	    supplier?: string;
	    document?: string;
	    due_date: string;
	    value: string;
	    category?: string;
	    status: string;
	
	    static createFrom(source: any = {}) {
	        return new DashboardPayableRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.supplier = source["supplier"];
	        this.document = source["document"];
	        this.due_date = source["due_date"];
	        this.value = source["value"];
	        this.category = source["category"];
	        this.status = source["status"];
	    }
	}
	export class DashboardReceiptRow {
	    date: string;
	    customer?: string;
	    document?: string;
	    method?: string;
	    value: string;
	
	    static createFrom(source: any = {}) {
	        return new DashboardReceiptRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.customer = source["customer"];
	        this.document = source["document"];
	        this.method = source["method"];
	        this.value = source["value"];
	    }
	}
	export class DashboardReceivableRow {
	    customer?: string;
	    origin: string;
	    payment_method?: string;
	    payment_group?: string;
	    due_date?: string;
	    gross_value?: string;
	    net_value?: string;
	    open_balance?: string;
	    status: string;
	
	    static createFrom(source: any = {}) {
	        return new DashboardReceivableRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.customer = source["customer"];
	        this.origin = source["origin"];
	        this.payment_method = source["payment_method"];
	        this.payment_group = source["payment_group"];
	        this.due_date = source["due_date"];
	        this.gross_value = source["gross_value"];
	        this.net_value = source["net_value"];
	        this.open_balance = source["open_balance"];
	        this.status = source["status"];
	    }
	}
	export class DashboardReceivablesByMethod {
	    pix: DashboardMetric;
	    boleto: DashboardMetric;
	    card: DashboardMetric;
	    bank_deposit: DashboardMetric;
	    digital_wallet: DashboardMetric;
	    unclassified: DashboardMetric;
	
	    static createFrom(source: any = {}) {
	        return new DashboardReceivablesByMethod(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pix = this.convertValues(source["pix"], DashboardMetric);
	        this.boleto = this.convertValues(source["boleto"], DashboardMetric);
	        this.card = this.convertValues(source["card"], DashboardMetric);
	        this.bank_deposit = this.convertValues(source["bank_deposit"], DashboardMetric);
	        this.digital_wallet = this.convertValues(source["digital_wallet"], DashboardMetric);
	        this.unclassified = this.convertValues(source["unclassified"], DashboardMetric);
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
	export class DependencyHealth {
	    name: string;
	    state: string;
	    detail?: string;
	
	    static createFrom(source: any = {}) {
	        return new DependencyHealth(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.state = source["state"];
	        this.detail = source["detail"];
	    }
	}
	export class NuvemPagoFutureImportFile {
	    name: string;
	    sha256: string;
	    receivable_count: number;
	    rejected_row_count: number;
	
	    static createFrom(source: any = {}) {
	        return new NuvemPagoFutureImportFile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.sha256 = source["sha256"];
	        this.receivable_count = source["receivable_count"];
	        this.rejected_row_count = source["rejected_row_count"];
	    }
	}
	export class NuvemPagoFutureImportIssue {
	    file: string;
	    line: number;
	    code: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new NuvemPagoFutureImportIssue(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.file = source["file"];
	        this.line = source["line"];
	        this.code = source["code"];
	        this.message = source["message"];
	    }
	}
	export class NuvemPagoFutureImportPreview {
	    files: NuvemPagoFutureImportFile[];
	    file_count: number;
	    receivable_count: number;
	    error_count: number;
	    ignored_count: number;
	    issues?: NuvemPagoFutureImportIssue[];
	    error_code?: string;
	    message?: string;
	
	    static createFrom(source: any = {}) {
	        return new NuvemPagoFutureImportPreview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.files = this.convertValues(source["files"], NuvemPagoFutureImportFile);
	        this.file_count = source["file_count"];
	        this.receivable_count = source["receivable_count"];
	        this.error_count = source["error_count"];
	        this.ignored_count = source["ignored_count"];
	        this.issues = this.convertValues(source["issues"], NuvemPagoFutureImportIssue);
	        this.error_code = source["error_code"];
	        this.message = source["message"];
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
	export class NuvemPagoFutureImportResult {
	    batch_id?: string;
	    status?: string;
	    records_read: number;
	    records_created: number;
	    records_updated: number;
	    records_failed: number;
	    ignored_count: number;
	    error_code?: string;
	    message?: string;
	
	    static createFrom(source: any = {}) {
	        return new NuvemPagoFutureImportResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.batch_id = source["batch_id"];
	        this.status = source["status"];
	        this.records_read = source["records_read"];
	        this.records_created = source["records_created"];
	        this.records_updated = source["records_updated"];
	        this.records_failed = source["records_failed"];
	        this.ignored_count = source["ignored_count"];
	        this.error_code = source["error_code"];
	        this.message = source["message"];
	    }
	}
	export class NuvemshopConfigRequest {
	    app_id: string;
	    redirect_uri: string;
	    client_secret: string;
	
	    static createFrom(source: any = {}) {
	        return new NuvemshopConfigRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.app_id = source["app_id"];
	        this.redirect_uri = source["redirect_uri"];
	        this.client_secret = source["client_secret"];
	    }
	}
	export class NuvemshopConfigResponse {
	    app_id?: string;
	    redirect_uri?: string;
	    secret_configured: boolean;
	    status?: string;
	    error_code?: string;
	    message?: string;
	
	    static createFrom(source: any = {}) {
	        return new NuvemshopConfigResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.app_id = source["app_id"];
	        this.redirect_uri = source["redirect_uri"];
	        this.secret_configured = source["secret_configured"];
	        this.status = source["status"];
	        this.error_code = source["error_code"];
	        this.message = source["message"];
	    }
	}

}

export namespace drememory {
	
	export class Source {
	    included: boolean;
	    inclusion_rule: string;
	    exclusion_reason?: string;
	    source_type: string;
	    source_record_id: string;
	    source_item_key?: string;
	    document_ref?: string;
	    // Go type: time
	    competence_date?: any;
	    category_id?: string;
	    source_status?: string;
	    // Go type: domain
	    source_amount?: any;
	    // Go type: domain
	    contribution_amount?: any;
	
	    static createFrom(source: any = {}) {
	        return new Source(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.included = source["included"];
	        this.inclusion_rule = source["inclusion_rule"];
	        this.exclusion_reason = source["exclusion_reason"];
	        this.source_type = source["source_type"];
	        this.source_record_id = source["source_record_id"];
	        this.source_item_key = source["source_item_key"];
	        this.document_ref = source["document_ref"];
	        this.competence_date = this.convertValues(source["competence_date"], null);
	        this.category_id = source["category_id"];
	        this.source_status = source["source_status"];
	        this.source_amount = this.convertValues(source["source_amount"], null);
	        this.contribution_amount = this.convertValues(source["contribution_amount"], null);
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
	export class Operand {
	    code: string;
	    // Go type: domain
	    amount?: any;
	    available: boolean;
	    unavailable_reason?: string;
	
	    static createFrom(source: any = {}) {
	        return new Operand(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.amount = this.convertValues(source["amount"], null);
	        this.available = source["available"];
	        this.unavailable_reason = source["unavailable_reason"];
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
	export class Step {
	    operation: string;
	    formula: string;
	    // Go type: domain
	    output?: any;
	    available: boolean;
	    unavailable_reason?: string;
	    operands: Operand[];
	
	    static createFrom(source: any = {}) {
	        return new Step(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.operation = source["operation"];
	        this.formula = source["formula"];
	        this.output = this.convertValues(source["output"], null);
	        this.available = source["available"];
	        this.unavailable_reason = source["unavailable_reason"];
	        this.operands = this.convertValues(source["operands"], Operand);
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
	export class Line {
	    id: number[];
	    code: string;
	    label: string;
	    // Go type: domain
	    amount?: any;
	    available: boolean;
	    unavailable_reason?: string;
	    steps: Step[];
	    sources: Source[];
	    tax_value_kind?: string;
	    tax_resolution?: financial.DRETaxResolution;
	
	    static createFrom(source: any = {}) {
	        return new Line(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.code = source["code"];
	        this.label = source["label"];
	        this.amount = this.convertValues(source["amount"], null);
	        this.available = source["available"];
	        this.unavailable_reason = source["unavailable_reason"];
	        this.steps = this.convertValues(source["steps"], Step);
	        this.sources = this.convertValues(source["sources"], Source);
	        this.tax_value_kind = source["tax_value_kind"];
	        this.tax_resolution = this.convertValues(source["tax_resolution"], financial.DRETaxResolution);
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
	
	export class Snapshot {
	    id: number[];
	    run_id: number[];
	    // Go type: time
	    period_start: any;
	    // Go type: time
	    period_end: any;
	    status: string;
	    rule_code: string;
	    rule_version: number;
	    input_hash: string;
	    lines: Line[];
	
	    static createFrom(source: any = {}) {
	        return new Snapshot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.run_id = source["run_id"];
	        this.period_start = this.convertValues(source["period_start"], null);
	        this.period_end = this.convertValues(source["period_end"], null);
	        this.status = source["status"];
	        this.rule_code = source["rule_code"];
	        this.rule_version = source["rule_version"];
	        this.input_hash = source["input_hash"];
	        this.lines = this.convertValues(source["lines"], Line);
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

export namespace financial {
	
	export class DREAmount {
	    // Go type: domain
	    Amount: any;
	    Available: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DREAmount(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Amount = this.convertValues(source["Amount"], null);
	        this.Available = source["Available"];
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
	export class DRETaxRate {
	    // Go type: domain
	    numerator: any;
	    // Go type: domain
	    denominator: any;
	    source_competence?: string;
	    tax_source_record_ids?: string[];
	    nf_source_record_ids?: string[];
	    used_fallback: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DRETaxRate(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.numerator = this.convertValues(source["numerator"], null);
	        this.denominator = this.convertValues(source["denominator"], null);
	        this.source_competence = source["source_competence"];
	        this.tax_source_record_ids = source["tax_source_record_ids"];
	        this.nf_source_record_ids = source["nf_source_record_ids"];
	        this.used_fallback = source["used_fallback"];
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
	export class DRETaxWeeklyContribution {
	    // Go type: time
	    start_date: any;
	    // Go type: time
	    end_date: any;
	    // Go type: domain
	    revenue: any;
	    revenue_kind: string;
	    revenue_source_ids?: string[];
	    // Go type: domain
	    tax_amount: any;
	
	    static createFrom(source: any = {}) {
	        return new DRETaxWeeklyContribution(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.start_date = this.convertValues(source["start_date"], null);
	        this.end_date = this.convertValues(source["end_date"], null);
	        this.revenue = this.convertValues(source["revenue"], null);
	        this.revenue_kind = source["revenue_kind"];
	        this.revenue_source_ids = source["revenue_source_ids"];
	        this.tax_amount = this.convertValues(source["tax_amount"], null);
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
	export class DRETaxResolution {
	    competence: string;
	    kind: string;
	    amount: DREAmount;
	    reason?: string;
	    rule_version: string;
	    tax_source_record_ids?: string[];
	    rate?: DRETaxRate;
	    weekly?: DRETaxWeeklyContribution[];
	    weekly_reason?: string;
	
	    static createFrom(source: any = {}) {
	        return new DRETaxResolution(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.competence = source["competence"];
	        this.kind = source["kind"];
	        this.amount = this.convertValues(source["amount"], DREAmount);
	        this.reason = source["reason"];
	        this.rule_version = source["rule_version"];
	        this.tax_source_record_ids = source["tax_source_record_ids"];
	        this.rate = this.convertValues(source["rate"], DRETaxRate);
	        this.weekly = this.convertValues(source["weekly"], DRETaxWeeklyContribution);
	        this.weekly_reason = source["weekly_reason"];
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

export namespace main {
	
	export class WailsIntegrationStatus {
	    provider: string;
	    status: string;
	    last_success_at?: string;
	    last_attempt_at?: string;
	    error_code?: string;
	
	    static createFrom(source: any = {}) {
	        return new WailsIntegrationStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.provider = source["provider"];
	        this.status = source["status"];
	        this.last_success_at = source["last_success_at"];
	        this.last_attempt_at = source["last_attempt_at"];
	        this.error_code = source["error_code"];
	    }
	}
	export class WailsHealthResponse {
	    service: string;
	    version: string;
	    state: string;
	    checked_at: string;
	    dependencies?: application.DependencyHealth[];
	
	    static createFrom(source: any = {}) {
	        return new WailsHealthResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.service = source["service"];
	        this.version = source["version"];
	        this.state = source["state"];
	        this.checked_at = source["checked_at"];
	        this.dependencies = this.convertValues(source["dependencies"], application.DependencyHealth);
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
	export class BootstrapState {
	    app_version: string;
	    worker: WailsHealthResponse;
	    integrations: WailsIntegrationStatus[];
	    error_code?: string;
	    message?: string;
	    checked_at: string;
	
	    static createFrom(source: any = {}) {
	        return new BootstrapState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.app_version = source["app_version"];
	        this.worker = this.convertValues(source["worker"], WailsHealthResponse);
	        this.integrations = this.convertValues(source["integrations"], WailsIntegrationStatus);
	        this.error_code = source["error_code"];
	        this.message = source["message"];
	        this.checked_at = source["checked_at"];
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
	export class WailsDRECalculationMemory {
	    snapshot?: drememory.Snapshot;
	    error_code?: string;
	    message?: string;
	
	    static createFrom(source: any = {}) {
	        return new WailsDRECalculationMemory(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.snapshot = this.convertValues(source["snapshot"], drememory.Snapshot);
	        this.error_code = source["error_code"];
	        this.message = source["message"];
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
	export class WailsDashboardSnapshot {
	    as_of: string;
	    last_bling_sync_at?: string;
	    data_state: string;
	    receivables: application.DashboardMetric;
	    receivables_by_method?: application.DashboardReceivablesByMethod;
	    future_b2c: application.DashboardMetric;
	    receipts_month: application.DashboardMetric;
	    receivables_received: application.DashboardMetric;
	    receivables_overdue: application.DashboardMetric;
	    receivables_due_next_90_days: application.DashboardMetric;
	    receivables_due_next_30_days: application.DashboardMetric;
	    payables: application.DashboardMetric;
	    payables_due_today: application.DashboardMetric;
	    payables_overdue: application.DashboardMetric;
	    payables_due_next_7_days: application.DashboardMetric;
	    payables_due_next_90_days: application.DashboardMetric;
	    payables_due_next_30_days: application.DashboardMetric;
	    cash_balance: application.DashboardMetric;
	    cash_flow?: application.DashboardCashFlow;
	    bank_balances?: application.DashboardBankBalance[];
	    payments_month: application.DashboardMetric;
	    capex_paid_month?: application.DashboardMetric;
	    capex_accumulated?: application.DashboardMetric;
	    receivable_rows?: application.DashboardReceivableRow[];
	    receipt_rows?: application.DashboardReceiptRow[];
	    payable_rows?: application.DashboardPayableRow[];
	    error_code?: string;
	    message?: string;
	
	    static createFrom(source: any = {}) {
	        return new WailsDashboardSnapshot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.as_of = source["as_of"];
	        this.last_bling_sync_at = source["last_bling_sync_at"];
	        this.data_state = source["data_state"];
	        this.receivables = this.convertValues(source["receivables"], application.DashboardMetric);
	        this.receivables_by_method = this.convertValues(source["receivables_by_method"], application.DashboardReceivablesByMethod);
	        this.future_b2c = this.convertValues(source["future_b2c"], application.DashboardMetric);
	        this.receipts_month = this.convertValues(source["receipts_month"], application.DashboardMetric);
	        this.receivables_received = this.convertValues(source["receivables_received"], application.DashboardMetric);
	        this.receivables_overdue = this.convertValues(source["receivables_overdue"], application.DashboardMetric);
	        this.receivables_due_next_90_days = this.convertValues(source["receivables_due_next_90_days"], application.DashboardMetric);
	        this.receivables_due_next_30_days = this.convertValues(source["receivables_due_next_30_days"], application.DashboardMetric);
	        this.payables = this.convertValues(source["payables"], application.DashboardMetric);
	        this.payables_due_today = this.convertValues(source["payables_due_today"], application.DashboardMetric);
	        this.payables_overdue = this.convertValues(source["payables_overdue"], application.DashboardMetric);
	        this.payables_due_next_7_days = this.convertValues(source["payables_due_next_7_days"], application.DashboardMetric);
	        this.payables_due_next_90_days = this.convertValues(source["payables_due_next_90_days"], application.DashboardMetric);
	        this.payables_due_next_30_days = this.convertValues(source["payables_due_next_30_days"], application.DashboardMetric);
	        this.cash_balance = this.convertValues(source["cash_balance"], application.DashboardMetric);
	        this.cash_flow = this.convertValues(source["cash_flow"], application.DashboardCashFlow);
	        this.bank_balances = this.convertValues(source["bank_balances"], application.DashboardBankBalance);
	        this.payments_month = this.convertValues(source["payments_month"], application.DashboardMetric);
	        this.capex_paid_month = this.convertValues(source["capex_paid_month"], application.DashboardMetric);
	        this.capex_accumulated = this.convertValues(source["capex_accumulated"], application.DashboardMetric);
	        this.receivable_rows = this.convertValues(source["receivable_rows"], application.DashboardReceivableRow);
	        this.receipt_rows = this.convertValues(source["receipt_rows"], application.DashboardReceiptRow);
	        this.payable_rows = this.convertValues(source["payable_rows"], application.DashboardPayableRow);
	        this.error_code = source["error_code"];
	        this.message = source["message"];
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

