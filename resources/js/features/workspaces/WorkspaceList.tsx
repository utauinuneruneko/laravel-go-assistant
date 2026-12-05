import { Link } from '@inertiajs/react';
import Button from '@/components/ui/Button';
import { formatDateTime } from '@/lib/format';
import type { Workspace } from '@/types/rag';

interface WorkspaceListProps {
    workspaces: Workspace[];
    onEdit: (workspace: Workspace) => void;
    onDelete: (workspace: Workspace) => void;
}

export default function WorkspaceList({ workspaces, onEdit, onDelete }: WorkspaceListProps) {
    return (
        <div className="grid gap-4 md:grid-cols-2">
            {workspaces.map((workspace) => (
                <article
                    key={workspace.id}
                    className="rounded-2xl border border-slate-200 bg-white p-5 shadow-sm transition hover:shadow-md"
                >
                    <div className="min-h-24">
                        <Link
                            href={`/workspaces/${workspace.id}`}
                            className="text-lg font-semibold text-slate-900 hover:text-blue-700"
                        >
                            {workspace.name}
                        </Link>
                        <p className="mt-2 line-clamp-2 text-sm leading-6 text-slate-500">
                            {workspace.description || '暂无描述'}
                        </p>
                    </div>
                    <p className="mt-4 text-xs text-slate-400">更新于 {formatDateTime(workspace.updated_at)}</p>
                    <div className="mt-5 flex items-center justify-between gap-3 border-t border-slate-100 pt-4">
                        <Link
                            href={`/workspaces/${workspace.id}`}
                            className="text-sm font-medium text-blue-600 hover:text-blue-800"
                        >
                            进入工作区 →
                        </Link>
                        <div className="flex gap-1">
                            <Button
                                type="button"
                                variant="ghost"
                                className="px-3 py-1.5"
                                onClick={() => onEdit(workspace)}
                            >
                                编辑
                            </Button>
                            <Button
                                type="button"
                                variant="ghost"
                                className="px-3 py-1.5 text-red-600 hover:bg-red-50"
                                onClick={() => onDelete(workspace)}
                            >
                                删除
                            </Button>
                        </div>
                    </div>
                </article>
            ))}
        </div>
    );
}
