import { Input, Label, TextArea, TextField } from '@heroui/react';

import ArrayField from '@/components/pages/ArrayField';
import FileField from '@/components/pages/FileField';
import FormError from '@/components/FormError';
import SelectField from '@/components/variables/SelectField';
import type { ArrayItem, PageTypeVariable, StoredFile, VariableValue } from '@/shared/types';

/** Edits the current value of one variable, whatever its kind. */
export default function VariableValueField({
    siteID,
    variable,
    label = variable.label,
    isRequired = false,
    value,
    files,
    isDisabled,
    errors,
    path,
    onChange,
}: {
    siteID: string;
    variable: PageTypeVariable;
    label?: string;
    isRequired?: boolean;
    value: VariableValue | undefined;
    files: StoredFile[];
    isDisabled: boolean;
    errors: Record<string, string | undefined>;
    path: string;
    onChange: (value: VariableValue) => void;
}) {
    const fieldLabel = isRequired ? `${label} *` : label;
    if (variable.type === 'array') {
        return (
            <ArrayField
                errors={errors}
                files={files}
                isDisabled={isDisabled}
                label={fieldLabel}
                path={path}
                siteID={siteID}
                value={Array.isArray(value) ? (value as ArrayItem[]) : []}
                variable={variable}
                onChange={onChange}
            />
        );
    }
    if (variable.type === 'image' || variable.type === 'file') {
        return (
            <FileField
                error={errors[path]}
                extensions={variable.settings?.extensions ?? []}
                files={files}
                isDisabled={isDisabled}
                kind={variable.type}
                label={fieldLabel}
                siteID={siteID}
                value={typeof value === 'string' ? value : ''}
                onChange={onChange}
            />
        );
    }

    if (variable.type === 'select') {
        return (
            <SelectField
                error={errors[path]}
                isDisabled={isDisabled}
                isRequired={isRequired}
                label={label}
                options={variable.settings?.options ?? []}
                value={typeof value === 'string' ? value : variable.default}
                onChange={onChange}
            />
        );
    }

    if (variable.type === 'textarea') {
        return (
            <TextField
                isDisabled={isDisabled}
                isRequired={isRequired}
                value={typeof value === 'string' ? value : variable.default}
                variant="secondary"
                onChange={onChange}
            >
                <Label>{label}</Label>
                <TextArea rows={4} placeholder={label} />
                <FormError>{errors[path]}</FormError>
            </TextField>
        );
    }

    return (
        <TextField
            isDisabled={isDisabled}
            isRequired={isRequired}
            value={typeof value === 'string' ? value : variable.default}
            variant="secondary"
            onChange={onChange}
        >
            <Label>{label}</Label>
            <Input
                max={variable.type === 'number' ? (variable.settings?.max ?? undefined) : undefined}
                min={variable.type === 'number' ? (variable.settings?.min ?? undefined) : undefined}
                placeholder={variable.type === 'number' ? undefined : label}
                step={variable.type === 'number' ? (variable.settings?.step ?? '1') : undefined}
                type={variable.type === 'number' ? 'number' : 'text'}
            />
            <FormError>{errors[path]}</FormError>
        </TextField>
    );
}
