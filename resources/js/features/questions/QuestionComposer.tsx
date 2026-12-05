import { useState, type FormEvent, type KeyboardEvent } from 'react';
import Button from '@/components/ui/Button';

interface QuestionComposerProps {
    submitting: boolean;
    onSubmit: (question: string) => Promise<void>;
}

export default function QuestionComposer({ submitting, onSubmit }: QuestionComposerProps) {
    const [question, setQuestion] = useState('');

    function submit(event: FormEvent) {
        event.preventDefault();
        if (!question.trim() || submitting) return;
        const value = question;
        setQuestion('');
        void onSubmit(value);
    }

    function keyDown(event: KeyboardEvent<HTMLTextAreaElement>) {
        if (event.key === 'Enter' && !event.shiftKey && !event.nativeEvent.isComposing) {
            event.preventDefault();
            if (question.trim() && !submitting) {
                const value = question;
                setQuestion('');
                void onSubmit(value);
            }
        }
    }

    return (
        <form onSubmit={submit} className="rounded-2xl border border-slate-200 bg-white p-4 shadow-sm">
            <textarea
                value={question}
                onChange={(event) => setQuestion(event.target.value)}
                onKeyDown={keyDown}
                rows={4}
                placeholder="输入关于当前知识库的问题…"
                className="w-full resize-none border-0 p-1 text-sm leading-6 outline-none placeholder:text-slate-400"
            />
            <div className="mt-3 flex items-center justify-between gap-4 border-t border-slate-100 pt-3">
                <span className="text-xs text-slate-400">Enter 发送，Shift + Enter 换行；每次提问相互独立</span>
                <Button type="submit" loading={submitting} disabled={!question.trim()}>
                    发送问题
                </Button>
            </div>
        </form>
    );
}
