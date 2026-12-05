import { useRef, useState } from 'react';
import { askQuestion } from '@/api/questions';
import { errorMessage } from '@/lib/format';
import { ApiError } from '@/types/api';
import type { QuestionEntry } from './types';

export function useQuestions(workspaceId: number) {
    const [entries, setEntries] = useState<QuestionEntry[]>([]);
    const [submitting, setSubmitting] = useState(false);
    const localIdRef = useRef(0);

    function updateEntry(localId: string, update: Partial<QuestionEntry>) {
        setEntries((current) => current.map((entry) => (entry.localId === localId ? { ...entry, ...update } : entry)));
    }

    async function submit(question: string) {
        const trimmed = question.trim();
        if (!trimmed || submitting) return;

        localIdRef.current += 1;
        const localId = `${Date.now()}-${localIdRef.current}`;
        setEntries((current) => [{ localId, question: trimmed, status: 'loading' }, ...current]);
        setSubmitting(true);

        try {
            const result = await askQuestion(workspaceId, trimmed);
            updateEntry(localId, { status: 'success', result });
        } catch (reason) {
            updateEntry(localId, {
                status: 'error',
                error: errorMessage(reason),
                errorCode: reason instanceof ApiError ? reason.code : 'unknown_error',
            });
        } finally {
            setSubmitting(false);
        }
    }

    return { entries, submitting, submit };
}
