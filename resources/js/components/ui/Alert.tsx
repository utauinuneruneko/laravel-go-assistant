import type { ReactNode } from 'react';

interface AlertProps {
    children: ReactNode;
    tone?: 'error' | 'info';
}

export default function Alert({ children, tone = 'error' }: AlertProps) {
    const styles =
        tone === 'error' ? 'border-red-200 bg-red-50 text-red-700' : 'border-blue-200 bg-blue-50 text-blue-700';

    return (
        <div role={tone === 'error' ? 'alert' : 'status'} className={`rounded-xl border px-4 py-3 text-sm ${styles}`}>
            {children}
        </div>
    );
}
