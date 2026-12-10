export interface Link {
    alias: string;
    url: string;
}

export interface LinkInput {
    url: string;
}

export class ApiError extends Error {
    constructor(
        readonly status: number,
        message: string,
    ) {
        super(message);
        this.name = 'ApiError';
    }
}

const endpoint = '/api/links';

function linkPath(alias: string): string {
    return `${endpoint}/${encodeURIComponent(alias)}`;
}

async function request(path: string, init?: RequestInit): Promise<Response> {
    const response = await fetch(path, init);
    if (!response.ok) {
        throw new ApiError(response.status, (await response.text()).trim() || response.statusText);
    }
    return response;
}

export async function listLinks(signal?: AbortSignal): Promise<Link[]> {
    const response = await request(endpoint, { signal });
    return response.json() as Promise<Link[]>;
}

export async function getLink(alias: string): Promise<Link> {
    const response = await request(linkPath(alias));
    return response.json() as Promise<Link>;
}

function writeOptions(method: 'POST' | 'PUT', input: LinkInput): RequestInit {
    return {
        method,
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(input),
    };
}

export async function createLink(alias: string, input: LinkInput): Promise<void> {
    await request(linkPath(alias), writeOptions('POST', input));
}

export async function updateLink(alias: string, input: LinkInput): Promise<void> {
    await request(linkPath(alias), writeOptions('PUT', input));
}

export async function deleteLink(alias: string): Promise<void> {
    await request(linkPath(alias), { method: 'DELETE' });
}
