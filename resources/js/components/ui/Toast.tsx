import { useEffect } from 'react';

export default function Toast({ message, onClose }: { message: string; onClose: () => void }) {
    useEffect(() => {
        const timer = window.setTimeout(onClose, 4000);
        return () => window.clearTimeout(timer);
    }, [message, onClose]);

    return (
        <div
            className="fixed top-5 right-5 z-50 flex max-w-sm items-start gap-3 rounded-xl border border-slate-200 bg-white px-4 py-3 text-sm text-slate-700 shadow-xl"
            role="status"
        >
            <span className="mt-1 size-2 shrink-0 rounded-full bg-emerald-500" />
            <span>{message}</span>
            <button
                type="button"
                className="ml-2 text-slate-400 hover:text-slate-700"
                onClick={onClose}
                aria-label="关闭通知"
            >
                ×
            </button>
        </div>
    );
}
