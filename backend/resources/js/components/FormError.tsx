import type { ReactNode } from 'react';

/** One error line under a form; renders nothing when there is no message. */
export default function FormError({ children }: { children?: ReactNode }) {
    if (!children) {
        return null;
    }

    return <p className="text-sm text-danger">{children}</p>;
}
