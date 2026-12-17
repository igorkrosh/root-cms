/** The tinted classes of one variable group palette entry. */
export interface GroupColor {
    headerRow: string;
    section: string;
}

const palette: GroupColor[] = [
    {
        headerRow: 'bg-sky-500/5',
        section: 'border border-sky-500/30 bg-sky-500/5',
    },
    {
        headerRow: 'bg-violet-500/5',
        section: 'border border-violet-500/30 bg-violet-500/5',
    },
    {
        headerRow: 'bg-emerald-500/5',
        section: 'border border-emerald-500/30 bg-emerald-500/5',
    },
    {
        headerRow: 'bg-amber-500/5',
        section: 'border border-amber-500/30 bg-amber-500/5',
    },
    {
        headerRow: 'bg-rose-500/5',
        section: 'border border-rose-500/30 bg-rose-500/5',
    },
    {
        headerRow: 'bg-cyan-500/5',
        section: 'border border-cyan-500/30 bg-cyan-500/5',
    },
];

/** Returns the palette entry for a group, stable for its name across edits. */
export function groupColor(group: string): GroupColor {
    let hash = 0;
    for (let index = 0; index < group.length; index += 1) {
        hash = (hash * 31 + group.charCodeAt(index)) >>> 0;
    }

    return palette[hash % palette.length];
}
