import { useEffect, useRef, type ReactNode } from 'react';

interface DialogProps {
    open: boolean;
    title: string;
    children: ReactNode;
    onClose: () => void;
}

export default function Dialog({ open, title, children, onClose }: DialogProps) {
    const ref = useRef<HTMLDialogElement>(null);

    useEffect(() => {
        const dialog = ref.current;
        if (!dialog) return;

        if (open && !dialog.open) dialog.showModal();
        if (!open && dialog.open) dialog.close();
    }, [open]);

    return (
        <dialog
            ref={ref}
            aria-label={title}
            className="w-[calc(100%-2rem)] max-w-lg rounded-2xl border border-slate-200 bg-white p-0 shadow-2xl backdrop:bg-slate-950/40"
            onCancel={(event) => {
                event.preventDefault();
                onClose();
            }}
            onClick={(event) => {
                if (event.target === event.currentTarget) onClose();
            }}
        >
            <div className="p-6">
                <div className="mb-5 flex items-center justify-between gap-4">
                    <h2 className="text-lg font-semibold text-slate-900">{title}</h2>
                    <button
                        type="button"
                        aria-label="关闭"
                        className="rounded-md px-2 py-1 text-xl leading-none text-slate-400 hover:bg-slate-100 hover:text-slate-700"
                        onClick={onClose}
                    >
                        ×
                    </button>
                </div>
                {children}
            </div>
        </dialog>
    );
}
