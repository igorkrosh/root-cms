/** The site shape shared props and every site screen use. */
export interface Site {
    id: string;
    name: string;
    host: string;
}

/** One host of a site. */
export interface Domain {
    host: string;
}

/** One page as the API returns it. */
export interface Page {
    id: string;
    path: string;
    title: string;
    status: 'draft' | 'published' | 'hidden';
    type_id: string | null;
    type_version_id: string | null;
    published_version_id: string | null;
    author?: Author;
    created_at: string;
    updated_at: string;
}

/** One uploaded image: `alt` is the name, or the file's uuid when it is unset. */
export interface Media {
    id: string;
    url: string;
    name: string;
    alt: string;
    content_type: string;
    size: number;
    created_at: string;
}

/** Options of a number variable: step is the increment from zero, '1' means integers. */
export interface VariableSettings {
    min: string | null;
    max: string | null;
    step: string | null;
}

/** One field a page type asks the editor to fill. */
export interface PageTypeVariable {
    key: string;
    label: string;
    type: 'text' | 'number' | 'image';
    default: string;
    settings: VariableSettings | null;
}

/** One layout the code ships; a page type renders through it. */
export interface PageTypeLayout {
    name: string;
    title: string;
}

/** One version of a page type: its layout and text fields. */
export interface PageTypeVersion {
    id: string;
    type_id: string;
    name: string;
    comment: string;
    layout: string;
    variables: PageTypeVariable[];
    revision: number;
    created_at: string;
    updated_at: string;
}

/** The site-scoped structure of a page. */
export interface PageType {
    id: string;
    name: string;
    active_version_id: string;
    layout: string;
    variables: PageTypeVariable[];
    created_at: string;
    updated_at: string;
}

export interface Author {
    id: string;
    email: string;
}

export interface SEO {
    title: string;
    description: string;
}

/** One mutable version of a page. */
export interface Version {
    id: string;
    page_id: string;
    title: string;
    seo: SEO;
    variables: Record<string, string>;
    author?: Author;
    actor_kind: string;
    name: string;
    comment: string;
    forked_from_version_id: string | null;
    revision: number;
    created_at: string;
    updated_at: string;
}

export interface List<T> {
    items: T[];
    total: number;
}

/** Props every Inertia page receives from the shared middleware. */
export interface SharedProps {
    [key: string]: unknown;
    name: string;
    status?: string | null;
    auth?: {
        user?: { id: string; email: string };
        permissions?: string[];
    };
    panelSites?: Site[];
}
