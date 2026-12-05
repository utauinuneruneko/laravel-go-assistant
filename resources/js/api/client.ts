import { ApiError, type ApiFailure, type ApiSuccess } from '@/types/api';

export async function apiRequest<T>(path: string, options: RequestInit = {}): Promise<T> {
    const headers = new Headers(options.headers);
    headers.set('Accept', 'application/json');

    if (options.body && !(options.body instanceof FormData) && !headers.has('Content-Type')) {
        headers.set('Content-Type', 'application/json');
    }

    try {
        const response = await fetch(`/api${path}`, { ...options, headers });
        if (response.status === 204) {
            return undefined as T;
        }

        const payload = (await response.json()) as ApiSuccess<T> | ApiFailure;
        if (!response.ok || !payload.success) {
            const error = payload.success ? undefined : payload.error;
            throw new ApiError(
                error?.message ?? `请求失败（HTTP ${response.status}）`,
                response.status,
                error?.code ?? 'http_error',
            );
        }

        return payload.data;
    } catch (error) {
        if (error instanceof ApiError || (error instanceof DOMException && error.name === 'AbortError')) {
            throw error;
        }

        throw new ApiError('网络请求失败，请检查服务是否可用', 0, 'network_error');
    }
}
