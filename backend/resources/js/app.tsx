import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';

import Admin from './layouts/Admin';

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#F53003',
    },
    // The panel shares one sidebar; the sign-in and error pages keep their
    // own full-page layout.
    layout: (name) => (name === 'Auth/Login' || name === 'Error' ? null : Admin),
});
