import { useEffect, useState, type FormEvent } from 'react';
import { createWorkspace, updateWorkspace } from '@/api/workspaces';
import Alert from '@/components/ui/Alert';
import Button from '@/components/ui/Button';
import Dialog from '@/components/ui/Dialog';
import FormField from '@/components/ui/FormField';
import { errorMessage } from '@/lib/format';
import type { Workspace } from '@/types/rag';

interface WorkspaceFormDialogProps {
    open: boolean;
    workspace: Workspace | null;
    onClose: () => void;
    onSaved: (workspace: Workspace) => void;
}

export default function WorkspaceFormDialog({ open, workspace, onClose, onSaved }: WorkspaceFormDialogProps) {
    const [name, setName] = useState('');
    const [description, setDescription] = useState('');
    const [submitting, setSubmitting] = useState(false);
    const [error, setError] = useState('');

    useEffect(() => {
        if (!open) return;
        setName(workspace?.name ?? '');
        setDescription(workspace?.description ?? '');
        setError('');
    }, [open, workspace]);

    async function submit(event: FormEvent) {
        event.preventDefault();
        if (!name.trim()) {
            setError('请输入工作区名称');
            return;
        }

        setSubmitting(true);
        setError('');
        try {
            const input = { name: name.trim(), description: description.trim() || null };
            const saved = workspace ? await updateWorkspace(workspace.id, input) : await createWorkspace(input);
            onSaved(saved);
        } catch (reason) {
            setError(errorMessage(reason));
        } finally {
            setSubmitting(false);
        }
    }

    return (
        <Dialog open={open} title={workspace ? '编辑工作区' : '新建工作区'} onClose={onClose}>
            <form onSubmit={submit} className="space-y-5">
                {error && <Alert>{error}</Alert>}
                <FormField label="名称" htmlFor="workspace-name">
                    <input
                        id="workspace-name"
                        value={name}
                        onChange={(event) => setName(event.target.value)}
                        placeholder="例如：产品知识库"
                        autoFocus
                        className="w-full rounded-lg border border-slate-300 px-3 py-2.5 text-sm outline-none focus:border-blue-500 focus:ring-2 focus:ring-blue-100"
                    />
                </FormField>
                <FormField label="描述" htmlFor="workspace-description" hint="可选，留空将清除已有描述">
                    <textarea
                        id="workspace-description"
                        value={description}
                        onChange={(event) => setDescription(event.target.value)}
                        placeholder="简要说明这个知识库的用途"
                        rows={3}
                        className="w-full resize-none rounded-lg border border-slate-300 px-3 py-2.5 text-sm outline-none focus:border-blue-500 focus:ring-2 focus:ring-blue-100"
                    />
                </FormField>
                <div className="flex justify-end gap-3">
                    <Button type="button" variant="secondary" onClick={onClose} disabled={submitting}>
                        取消
                    </Button>
                    <Button type="submit" loading={submitting}>
                        {workspace ? '保存修改' : '创建工作区'}
                    </Button>
                </div>
            </form>
        </Dialog>
    );
}
