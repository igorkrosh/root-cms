import { useForm } from '@inertiajs/react';
import { Button } from '@heroui/react';
import { Save } from 'lucide-react';
import type { FormEvent } from 'react';

import FormError from '@/components/FormError';
import VariableDefinitions from '@/components/variables/VariableDefinitions';
import type { GlobalVariable, GlobalVariableList, PageTypeVariable, StoredFile, VariableValue } from '@/shared/types';

interface Props {
    siteID: string;
    variables: GlobalVariableList;
    files: StoredFile[];
    canWrite: boolean;
}

function defaultValue(variable: PageTypeVariable): VariableValue {
    return variable.type === 'array' ? [] : variable.default;
}

/** Edits the site-wide variables and their live values. */
export default function Show({ siteID, variables, files, canWrite }: Props) {
    const form = useForm<{ variables: GlobalVariable[]; revision: number }>({
        variables: variables.items,
        revision: variables.revision,
    });

    const currentValues = Object.fromEntries(form.data.variables.map((variable) => [variable.key, variable.value]));

    function setVariables(next: PageTypeVariable[], nextValues?: Record<string, VariableValue>) {
        const values = nextValues ?? currentValues;
        form.setData(
            'variables',
            next.map((variable) => ({
                ...variable,
                value: values[variable.key] ?? defaultValue(variable),
            })),
        );
    }

    function save(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        form.put(`/sites/${siteID}/variables`, { preserveScroll: true });
    }

    return (
        <form className="flex w-full flex-col gap-6" onSubmit={save}>
            <div className="min-w-0 space-y-1">
                <h1 className="text-2xl font-semibold tracking-tight">Global variables</h1>
                <p className="text-sm text-muted">
                    Site-wide values available in every layout as <code>.Globals.key</code>. Saving updates the public
                    site immediately.
                </p>
            </div>

            <FormError>{form.errors.revision}</FormError>

            <VariableDefinitions
                canManage={canWrite}
                description="Fields the layouts read, top to bottom."
                errors={form.errors}
                files={files}
                siteID={siteID}
                values={currentValues}
                variables={form.data.variables}
                onChange={setVariables}
            />

            {canWrite ? (
                <div className="flex justify-end">
                    <Button isDisabled={form.processing} type="submit">
                        <Save aria-hidden className="size-4" />
                        Save variables
                    </Button>
                </div>
            ) : null}
        </form>
    );
}
