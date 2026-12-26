/** The site shape shared props and every site screen use. */
export interface Site {
    id: string;
    name: string;
    theme: string;
    host: string;
}

/** One installed theme a site can render through. */
export interface Theme {
    name: string;
    title: string;
}

/** One panel-managed account and its predefined role. */
export interface UserAccount {
    id: string;
    email: string;
    role: string;
    is_active: boolean;
    created_at: string;
    updated_at: string;
}

/** One workspace-wide setting. */
export interface Setting {
    id: string;
    name: string;
    key: string;
    value: string;
    category: string;
    created_at: string;
    updated_at: string;
}

/** A page of settings with the categories available for filtering. */
export interface SettingList {
    items: Setting[];
    total: number;
    categories: string[];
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

/** One uploaded file; an image is a file with an image content type. */
export interface StoredFile {
    id: string;
    url: string;
    name: string;
    alt: string;
    content_type: string;
    size: number;
    created_at: string;
}

/** One element of an array variable, keyed by its field keys. */
export type ArrayItem = Record<string, string>;

/** A stored variable value: scalar kinds are strings, arrays are item lists. */
export type VariableValue = string | ArrayItem[];

/** One choice of a select variable. */
export interface VariableOption {
    value: string;
    label: string;
}

/** Options of a number, select, file or array variable. */
export interface VariableSettings {
    min: string | null;
    max: string | null;
    step: string | null;
    options?: VariableOption[];
    extensions?: string[];
    maxItems?: number | null;
    fields?: PageTypeVariable[];
}

/** One field a page type asks the editor to fill. */
export interface PageTypeVariable {
    key: string;
    label: string;
    type: 'text' | 'textarea' | 'number' | 'select' | 'image' | 'file' | 'array';
    default: string;
    group: string;
    settings: VariableSettings | null;
}

/** One site-wide variable with its current value. */
export interface GlobalVariable extends PageTypeVariable {
    value: VariableValue;
}

/** The site-wide variables and the revision they were read at. */
export interface GlobalVariableList {
    items: GlobalVariable[];
    revision: number;
}

/** One layout the code ships; a page type renders through it. */
export interface PageTypeLayout {
    name: string;
    title: string;
}

/** One version of a page type: its layout and variables. */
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
    variables: Record<string, VariableValue>;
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
