import type { Link } from '../api/links';
import { Icon } from './Icon';

interface LinkListProps {
    links: Link[];
    loading: boolean;
    disabled: boolean;
    onEdit: (link: Link) => void;
    onDelete: (link: Link) => void;
}

export function LinkList({ links, loading, disabled, onEdit, onDelete }: LinkListProps) {
    if (loading && links.length === 0) return <p className="empty">Chargement des raccourcis…</p>;
    if (links.length === 0) return <p className="empty">Aucun raccourci pour le moment.</p>;

    return (
        <div className="table-wrapper">
            <table aria-label="Raccourcis">
                <thead>
                    <tr>
                        <th scope="col">Raccourci</th>
                        <th scope="col">Destination</th>
                        <th scope="col">Actions</th>
                    </tr>
                </thead>
                <tbody>
                    {links.map((link) => (
                        <tr key={link.alias}>
                            <td>
                                <a className="shortcut" href={'/' + encodeURIComponent(link.alias)}>
                                    <span className="shortcut-name">/{link.alias}</span>
                                    <Icon name="arrow-up-right" className="shortcut-icon" />
                                </a>
                            </td>
                            <td className="destination">
                                <span className="destination-content">
                                    <Icon name="arrow-right" /> <span>{link.url}</span>
                                </span>
                            </td>
                            <td>
                                <div className="row-actions">
                                    <button
                                        className="icon-button"
                                        aria-label="Modifier"
                                        title="Modifier"
                                        onClick={() => onEdit(link)}
                                        disabled={disabled}
                                    >
                                        <Icon name="edit" />
                                    </button>
                                    <button
                                        className="icon-button delete-button"
                                        aria-label="Supprimer"
                                        title="Supprimer"
                                        onClick={() => onDelete(link)}
                                        disabled={disabled}
                                    >
                                        <Icon name="trash" />
                                    </button>
                                </div>
                            </td>
                        </tr>
                    ))}
                </tbody>
            </table>
        </div>
    );
}
