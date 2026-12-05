export default function Loading({ label = '加载中…' }: { label?: string }) {
    return (
        <div role="status" className="flex items-center justify-center gap-3 py-16 text-sm text-slate-500">
            <span className="size-5 animate-spin rounded-full border-2 border-blue-600 border-t-transparent" />
            {label}
        </div>
    );
}
