import { Toast, toast } from '@heroui/react';
import { usePage } from '@inertiajs/react';
import { useEffect } from 'react';

/**
 * Shows the session "status" flash as a toast, for a redirect that has no form
 * to print the message next to. Mount it once per layout.
 */
export default function Flash() {
    const { status } = usePage<{ status?: string }>().props;

    useEffect(() => {
        if (status) {
            toast.warning(status);
        }
    }, [status]);

    return <Toast.Provider />;
}
