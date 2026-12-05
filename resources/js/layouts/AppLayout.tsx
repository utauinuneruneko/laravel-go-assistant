import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

export default function AppLayout({ children }: { children: ReactNode }) {
    return (
        <div className="min-h-screen bg-slate-50 text-slate-900">
            <header className="border-b border-slate-200 bg-white">
                <div className="mx-auto flex h-16 max-w-6xl items-center justify-between px-4 sm:px-6">
                    <Link href="/workspaces" className="flex items-center gap-3 font-semibold tracking-tight">
                        <span className="flex size-9 items-center justify-center rounded-xl bg-blue-600 text-sm text-white">
                            RAG
                        </span>
                        <span>知识库助手</span>
                    </Link>
                    <Link href="/workspaces" className="text-sm font-medium text-slate-600 hover:text-blue-700">
                        工作区
                    </Link>
                </div>
            </header>
            <main className="mx-auto max-w-6xl px-4 py-8 sm:px-6">{children}</main>
        </div>
    );
}
