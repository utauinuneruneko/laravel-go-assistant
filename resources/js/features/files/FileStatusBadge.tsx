import type { EmbeddingStatus } from '@/types/rag';

const statuses: Record<EmbeddingStatus, { label: string; styles: string }> = {
    pending: { label: '排队中', styles: 'border-amber-200 bg-amber-50 text-amber-700' },
    processing: { label: '索引中', styles: 'border-blue-200 bg-blue-50 text-blue-700' },
    done: { label: '可问答', styles: 'border-emerald-200 bg-emerald-50 text-emerald-700' },
    failed: { label: '索引失败', styles: 'border-red-200 bg-red-50 text-red-700' },
    unknown: { label: '未知状态', styles: 'border-slate-200 bg-slate-50 text-slate-600' },
};

export default function FileStatusBadge({ status }: { status: EmbeddingStatus }) {
    const value = statuses[status] ?? statuses.unknown;
    return (
        <span
            className={`inline-flex items-center gap-1.5 rounded-full border px-2.5 py-1 text-xs font-medium ${value.styles}`}
        >
            {status === 'processing' && (
                <span className="size-3 animate-spin rounded-full border border-current border-t-transparent" />
            )}
            {value.label}
        </span>
    );
}
