import { useState } from 'react';
import { Header } from './components/Header';
import { Icon } from './components/Icon';
import { LinkEditor } from './components/LinkEditor';
import { LinkList } from './components/LinkList';
import { useLinks } from './hooks/useLinks';
import type { Editor } from './hooks/useLinks';
import type { Link } from './api/links';

export function App() {
    const data = useLinks();
    const [editor, setEditor] = useState<Editor | null>(null);

    async function save(alias: string, url: string) {
        const success =
            editor?.mode === 'edit' ? await data.update(alias, url) : await data.create(alias, url);
        if (success) setEditor(null);
    }

    async function remove(link: Link) {
        const success = await data.remove(link.alias);
        if (success && editor?.mode === 'edit' && editor.link.alias === link.alias) {
            setEditor(null);
        }
    }

    const disabled = data.busy || data.loading;

    return (
        <>
            <Header />
            <main className="main-content">
                <div className="intro">
                    <h1>
                        Tapez{' '}
                        <code
                            className="command-example"
                            title="Le domaine go sera activé lors de la configuration DNS."
                        >
                            go/<span>nom</span>
                        </code>
                    </h1>
                    <p className="description">Un alias court pour tous vos liens favoris.</p>
                </div>
                <div className="list-heading">
                    <div className="list-title">
                        <h2>Raccourcis</h2>
                        <span className="count">{data.links.length}</span>
                    </div>
                    <button
                        className="button primary"
                        onClick={() => setEditor({ mode: 'create' })}
                        disabled={disabled}
                    >
                        <Icon name="plus" /> Créer un raccourci
                    </button>
                </div>
                {data.error && (
                    <div className="feedback error" role="alert">
                        {data.error}{' '}
                        <button
                            className="button secondary"
                            onClick={() => void data.refresh()}
                            disabled={disabled}
                        >
                            Actualiser
                        </button>
                    </div>
                )}
                {data.notice && (
                    <p role="status" className="feedback success">
                        {data.notice}
                    </p>
                )}
                {editor && (
                    <LinkEditor
                        key={editor.mode === 'edit' ? editor.link.alias : 'create'}
                        editor={editor}
                        busy={disabled}
                        onSubmit={save}
                        onCancel={() => setEditor(null)}
                    />
                )}
                <section className="panel list-panel" aria-label="Liste des raccourcis">
                    <LinkList
                        links={data.links}
                        loading={data.loading}
                        disabled={disabled}
                        onEdit={(link) => setEditor({ mode: 'edit', link })}
                        onDelete={(link) => void remove(link)}
                    />
                </section>
            </main>
        </>
    );
}
