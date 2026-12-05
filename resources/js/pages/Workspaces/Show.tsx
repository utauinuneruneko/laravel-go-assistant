import { Head, Link } from '@inertiajs/react';
import { useCallback, useEffect, useState } from 'react';
import { getWorkspace } from '@/api/workspaces';
import Alert from '@/components/ui/Alert';
import Loading from '@/components/ui/Loading';
import Tabs from '@/components/ui/Tabs';
import Toast from '@/components/ui/Toast';
import FilesPanel from '@/features/files/FilesPanel';
import { useFiles } from '@/features/files/useFiles';
import QuestionsPanel from '@/features/questions/QuestionsPanel';
import { useQuestions } from '@/features/questions/useQuestions';
import AppLayout from '@/layouts/AppLayout';
import { errorMessage } from '@/lib/format';
import type { Workspace } from '@/types/rag';

export default function Show({ workspaceId }: { workspaceId: number }) {
    const [workspace, setWorkspace] = useState<Workspace | null>(null);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState('');
    const [activeTab, setActiveTab] = useState('files');
    const [toast, setToast] = useState('');
    const showToast = useCallback((message: string) => setToast(message), []);
    const fileManager = useFiles(workspaceId, showToast);
    const questionManager = useQuestions(workspaceId);

    useEffect(() => {
        const controller = new AbortController();
        setLoading(true);
        setError('');
        void getWorkspace(workspaceId, controller.signal)
            .then(setWorkspace)
            .catch((reason: unknown) => {
                if (!(reason instanceof DOMException && reason.name === 'AbortError')) {
                    setError(errorMessage(reason));
                }
            })
            .finally(() => {
                if (!controller.signal.aborted) setLoading(false);
            });
        return () => controller.abort();
    }, [workspaceId]);

    return (
        <AppLayout>
            <Head title={workspace ? `${workspace.name} - 知识库` : '工作区'} />
            <Link href="/workspaces" className="text-sm font-medium text-slate-500 hover:text-blue-700">
                ← 返回工作区列表
            </Link>

            {loading ? (
                <Loading label="正在加载工作区…" />
            ) : error ? (
                <div className="mt-6">
                    <Alert>
                        <p>{error}</p>
                        <Link href="/workspaces" className="mt-3 inline-block font-medium underline">
                            返回工作区列表
                        </Link>
                    </Alert>
                </div>
            ) : workspace ? (
                <>
                    <div className="mt-5 mb-7">
                        <h1 className="text-2xl font-bold tracking-tight">{workspace.name}</h1>
                        <p className="mt-2 text-sm leading-6 text-slate-500">{workspace.description || '暂无描述'}</p>
                    </div>
                    <Tabs
                        items={[
                            { id: 'files', label: '文件管理' },
                            { id: 'questions', label: '知识库问答' },
                        ]}
                        value={activeTab}
                        onChange={setActiveTab}
                    />
                    {activeTab === 'files' ? (
                        <FilesPanel manager={fileManager} />
                    ) : (
                        <QuestionsPanel manager={questionManager} onOpenFiles={() => setActiveTab('files')} />
                    )}
                </>
            ) : null}
            {toast && <Toast message={toast} onClose={() => setToast('')} />}
        </AppLayout>
    );
}
