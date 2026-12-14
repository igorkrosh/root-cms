import { Button, Card, Input, Label, TextField } from '@heroui/react';
import { ArrowDown, ArrowUp, Plus, Trash2 } from 'lucide-react';

import FileField from '@/components/pages/FileField';
import FormError from '@/components/FormError';
import type { ArrayItem, PageTypeVariable, StoredFile } from '@/shared/types';

/** Edits the ordered items of an array variable, one card per element. */
export default function ArrayField({
    siteID,
    variable,
    value,
    files,
    isDisabled,
    errors,
    path,
    onChange,
}: {
    siteID: string;
    variable: PageTypeVariable;
    value: ArrayItem[];
    files: StoredFile[];
    isDisabled: boolean;
    errors: Record<string, string | undefined>;
    path: string;
    onChange: (value: ArrayItem[]) => void;
}) {
    const fields = variable.settings?.fields ?? [];
    const maxItems = variable.settings?.maxItems ?? 100;

    function update(index: number, key: string, fieldValue: string) {
        onChange(value.map((item, position) => (position === index ? { ...item, [key]: fieldValue } : item)));
    }

    function move(index: number, delta: number) {
        const target = index + delta;
        if (target < 0 || target >= value.length) {
            return;
        }
        const next = [...value];
        [next[index], next[target]] = [next[target], next[index]];
        onChange(next);
    }

    function remove(index: number) {
        onChange(value.filter((_, position) => position !== index));
    }

    function add() {
        const item: ArrayItem = {};
        for (const field of fields) {
            item[field.key] = field.default;
        }
        onChange([...value, item]);
    }

    return (
        <div className="flex flex-col gap-3">
            <Label>{variable.label}</Label>
            {value.length === 0 ? <p className="text-sm text-muted">No items yet.</p> : null}
            {value.map((item, index) => (
                <Card key={index}>
                    <Card.Header className="flex flex-row items-center justify-between gap-2">
                        <Card.Title>Item {index + 1}</Card.Title>
                        {isDisabled ? null : (
                            <div className="flex items-center gap-1">
                                <Button
                                    isIconOnly
                                    aria-label={`Move item ${index + 1} up`}
                                    className="text-muted"
                                    isDisabled={index === 0}
                                    size="sm"
                                    type="button"
                                    variant="ghost"
                                    onPress={() => move(index, -1)}
                                >
                                    <ArrowUp aria-hidden className="size-4" />
                                </Button>
                                <Button
                                    isIconOnly
                                    aria-label={`Move item ${index + 1} down`}
                                    className="text-muted"
                                    isDisabled={index === value.length - 1}
                                    size="sm"
                                    type="button"
                                    variant="ghost"
                                    onPress={() => move(index, 1)}
                                >
                                    <ArrowDown aria-hidden className="size-4" />
                                </Button>
                                <Button
                                    isIconOnly
                                    aria-label={`Remove item ${index + 1}`}
                                    className="text-danger"
                                    size="sm"
                                    type="button"
                                    variant="ghost"
                                    onPress={() => remove(index)}
                                >
                                    <Trash2 aria-hidden className="size-4" />
                                </Button>
                            </div>
                        )}
                    </Card.Header>
                    <Card.Content className="flex flex-col gap-4">
                        {fields.map((field) => {
                            const fieldValue = item[field.key] ?? field.default;
                            const fieldPath = `${path}.${index}.${field.key}`;
                            if (field.type === 'image' || field.type === 'file') {
                                return (
                                    <FileField
                                        key={field.key}
                                        error={errors[fieldPath]}
                                        extensions={field.settings?.extensions ?? []}
                                        files={files}
                                        isDisabled={isDisabled}
                                        kind={field.type}
                                        label={field.label}
                                        siteID={siteID}
                                        value={fieldValue}
                                        onChange={(next) => update(index, field.key, next)}
                                    />
                                );
                            }

                            return (
                                <TextField
                                    isDisabled={isDisabled}
                                    key={field.key}
                                    value={fieldValue}
                                    variant="secondary"
                                    onChange={(next) => update(index, field.key, next)}
                                >
                                    <Label>{field.label}</Label>
                                    <Input
                                        max={field.type === 'number' ? (field.settings?.max ?? undefined) : undefined}
                                        min={field.type === 'number' ? (field.settings?.min ?? undefined) : undefined}
                                        placeholder={field.type === 'number' ? undefined : field.label}
                                        step={field.type === 'number' ? (field.settings?.step ?? '1') : undefined}
                                        type={field.type === 'number' ? 'number' : 'text'}
                                    />
                                    <FormError>{errors[fieldPath]}</FormError>
                                </TextField>
                            );
                        })}
                    </Card.Content>
                </Card>
            ))}
            <FormError>{errors[path]}</FormError>
            {isDisabled ? null : (
                <Button
                    className="w-fit"
                    isDisabled={value.length >= maxItems}
                    size="sm"
                    type="button"
                    variant="secondary"
                    onPress={add}
                >
                    <Plus aria-hidden className="size-4" />
                    Add item
                </Button>
            )}
        </div>
    );
}
