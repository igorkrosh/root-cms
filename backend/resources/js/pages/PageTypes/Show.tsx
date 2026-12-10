import { useForm } from '@inertiajs/react';
import { Button } from '@heroui/react';
import { Save } from 'lucide-react';
import type { FormEvent } from 'react';

import DeleteTypeButton from '@/components/page-types/DeleteTypeButton';
import TypeForm, { type TypeFormData } from '@/components/page-types/TypeForm';
import type { List, PageType, PageTypeLayout } from '@/shared/types';

interface Props {
    siteID: string;
    type: PageType;
    layouts: List<PageTypeLayout>;
    canManage: boolean;
}

const dateFormat = new Intl.DateTimeFormat(undefined, {
    dateStyle: 'medium',
    timeStyle: 'short',
});

export default function Show({ siteID, type, layouts, canManage }: Props) {
    const form = useForm<TypeFormData>({
        name: type.name,
        layout: type.layout,
        variables: type.variables,
    });

    function save() {
        form.put(`/sites/${siteID}/page-types/${type.id}`, { preserveScroll: true });
    }

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        save();
    }

    return (
        <div className="flex w-full flex-col gap-6">
            <div className="flex flex-wrap items-start justify-between gap-4">
                <div className="min-w-0 space-y-1">
                    <h1 className="truncate text-2xl font-semibold tracking-tight">{form.data.name || type.name}</h1>
                    <div className="flex flex-wrap items-center gap-2 text-sm text-muted">
                        <span>
                            Layout <code className="text-foreground">{form.data.layout}</code>
                        </span>
                        <span>· Updated {dateFormat.format(new Date(type.updated_at))}</span>
                    </div>
                </div>
                {canManage ? (
                    <div className="flex flex-wrap items-center gap-2">
                        <DeleteTypeButton siteID={siteID} type={type} />
                        <Button isDisabled={form.processing || !form.isDirty} onPress={save}>
                            <Save aria-hidden className="size-4" />
                            {form.processing ? 'Saving…' : 'Save'}
                        </Button>
                    </div>
                ) : null}
            </div>

            {canManage ? null : <p className="text-sm text-muted">Only an administrator can edit page types.</p>}

            <TypeForm
                canManage={canManage}
                form={form}
                layouts={layouts}
                onSubmit={submit}
                updatedAt={type.updated_at}
            />
        </div>
    );
}
