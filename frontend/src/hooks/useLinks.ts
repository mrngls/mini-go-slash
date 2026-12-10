import { useEffect, useState } from 'react';
import { createLink, deleteLink, listLinks, updateLink } from '../api/links';
import type { Link } from '../api/links';

export type Editor = { mode: 'create' } | { mode: 'edit'; link: Link };

function errorMessage(error: unknown): string {
    return error instanceof Error ? error.message : 'Service indisponible.';
}

export function useLinks() {
    const [links, setLinks] = useState<Link[]>([]);
    const [loading, setLoading] = useState(true);
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState('');
    const [notice, setNotice] = useState('');

    useEffect(() => {
        const controller = new AbortController();
        void listLinks(controller.signal)
            .then(setLinks)
            .catch((err: unknown) => {
                if (!controller.signal.aborted) setError(errorMessage(err));
            })
            .finally(() => {
                if (!controller.signal.aborted) setLoading(false);
            });
        return () => controller.abort();
    }, []);

    async function refresh() {
        setLoading(true);
        setError('');
        try {
            setLinks(await listLinks());
        } catch (err) {
            setError(errorMessage(err));
        } finally {
            setLoading(false);
        }
    }

    async function mutate(operation: () => Promise<void>, message: string): Promise<boolean> {
        setBusy(true);
        setError('');
        setNotice('');
        try {
            await operation();
        } catch (err) {
            setError(errorMessage(err));
            setBusy(false);
            return false;
        }
        // The mutation succeeded, even if the subsequent list refresh fails.
        await refresh();
        setNotice(message);
        setBusy(false);
        return true;
    }

    return {
        links,
        loading,
        busy,
        error,
        notice,
        refresh,
        create: (alias: string, url: string) =>
            mutate(() => createLink(alias, { url }), 'Raccourci créé.'),
        update: (alias: string, url: string) =>
            mutate(() => updateLink(alias, { url }), 'Raccourci modifié.'),
        remove: (alias: string) => mutate(() => deleteLink(alias), 'Raccourci supprimé.'),
    };
}
