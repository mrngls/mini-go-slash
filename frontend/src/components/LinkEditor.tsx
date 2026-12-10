import { useState } from 'react';
import type { FormEvent } from 'react';
import type { Editor } from '../hooks/useLinks';

interface LinkEditorProps {
    editor: Editor;
    busy: boolean;
    onSubmit: (alias: string, url: string) => Promise<void>;
    onCancel: () => void;
}

export function LinkEditor({ editor, busy, onSubmit, onCancel }: LinkEditorProps) {
    const editing = editor.mode === 'edit';
    const [alias, setAlias] = useState(editing ? editor.link.alias : '');
    const [url, setUrl] = useState(editing ? editor.link.url : '');

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        void onSubmit(alias.trim(), url.trim());
    }

    return (
        <section className="panel editor" aria-labelledby="editor-title">
            <h2 id="editor-title">{editing ? 'Modifier le raccourci' : 'Nouveau raccourci'}</h2>
            <form onSubmit={submit}>
                <div className="fields">
                    <label>
                        Alias
                        <input
                            value={alias}
                            onChange={(e) => setAlias(e.target.value)}
                            pattern="[A-Za-z0-9_\-]+"
                            required
                            readOnly={editing}
                            disabled={busy}
                            placeholder="documentation"
                        />
                    </label>
                    <label>
                        Destination
                        <input
                            type="url"
                            value={url}
                            onChange={(e) => setUrl(e.target.value)}
                            required
                            disabled={busy}
                            placeholder="https://example.com/"
                        />
                    </label>
                </div>
                <div className="editor-actions">
                    <button
                        type="button"
                        className="button secondary"
                        onClick={onCancel}
                        disabled={busy}
                    >
                        Annuler
                    </button>
                    <button type="submit" className="button primary" disabled={busy}>
                        {editing ? 'Enregistrer' : 'Créer'}
                    </button>
                </div>
            </form>
        </section>
    );
}
