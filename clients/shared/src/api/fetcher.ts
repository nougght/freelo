import type { Error as ApiErrorBody } from './generated/model';

// set by the app: web keeps the token in localStorage, mobile in SecureStore
export interface ApiConfig {
    baseUrl: string;
    getAccessToken: () => string | null;
    onUnauthorized?: () => void;
}

const config: ApiConfig = {
    baseUrl: '/api/v1',
    getAccessToken: () => null,
};

export function configureApi(next: Partial<ApiConfig>) {
    Object.assign(config, next);
}

export class ApiError<T = ApiErrorBody> extends Error {
    readonly status: number;
    readonly body: T | null;

    constructor(status: number, body: T | null) {
        super(isErrorBody(body) ? body.message : `HTTP ${status}`);
        this.name = 'ApiError';
        this.status = status;
        this.body = body;
    }

    get key(): string | undefined {
        return isErrorBody(this.body) ? this.body.key : undefined;
    }
}

function isErrorBody(v: unknown): v is ApiErrorBody {
    return typeof v === 'object' && v !== null && 'key' in v && 'message' in v;
}

export type ErrorType<T> = ApiError<T>;
export type BodyType<T> = T;

async function readBody(res: Response): Promise<unknown> {
    if (res.status === 204 || res.status === 205) return null;
    const text = await res.text();
    if (!text) return null;
    if (res.headers.get('content-type')?.includes('application/json')) {
        return JSON.parse(text);
    }
    return text;
}

export async function apiFetch<T>(url: string, options: RequestInit = {}): Promise<T> {
    const headers = new Headers(options.headers);
    const token = config.getAccessToken();
    if (token && !headers.has('Authorization')) {
        headers.set('Authorization', `Bearer ${token}`);
    }

    const res = await fetch(`${config.baseUrl}${url}`, { ...options, headers });
    const body = await readBody(res);

    if (!res.ok) {
        if (res.status === 401 && token) config.onUnauthorized?.();
        throw new ApiError(res.status, body as ApiErrorBody | null);
    }
    return body as T;
}
