import { Label, ListBox, Select } from '@heroui/react';

import FormError from '@/components/FormError';
import type { VariableOption } from '@/shared/types';

/** Chooses one option of a select variable, storing the option value. */
export default function SelectField({
    label,
    options,
    value,
    isRequired = false,
    isDisabled = false,
    error,
    onChange,
}: {
    label: string;
    options: VariableOption[];
    value: string;
    isRequired?: boolean;
    isDisabled?: boolean;
    error?: string;
    onChange: (value: string) => void;
}) {
    return (
        <Select
            isDisabled={isDisabled}
            isRequired={isRequired}
            value={value}
            variant="secondary"
            onChange={(next) => onChange(next == null ? '' : String(next))}
        >
            <Label>{label}</Label>
            <Select.Trigger>
                <Select.Value />
                <Select.Indicator />
            </Select.Trigger>
            <Select.Popover>
                <ListBox>
                    <ListBox.Item id="" textValue="—">
                        —
                        <ListBox.ItemIndicator />
                    </ListBox.Item>
                    {options.map((option, index) => (
                        <ListBox.Item key={`${option.value}-${index}`} id={option.value} textValue={option.label}>
                            {option.label}
                            <ListBox.ItemIndicator />
                        </ListBox.Item>
                    ))}
                </ListBox>
            </Select.Popover>
            <FormError>{error}</FormError>
        </Select>
    );
}
