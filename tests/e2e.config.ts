import type { E2EConfig } from 'e2e';
import { web } from '@e2e-dev/web';

export default {
  tests: '*.e2e.ts',
  targets: [
    {
      name: 'web',
      engine: web({
        browser: 'chromium',
        viewport: { width: 1400, height: 900 },
        colorScheme: 'light',
      }),
      app: {
        url: 'http://127.0.0.1:0',
        permissions: {
          'clipboard-read': 'grant',
          'clipboard-write': 'grant',
        },
        command: {
          executable: process.execPath,
          args: ['serve.mjs', '{port}'],
        },
      },
    },
  ],
} satisfies E2EConfig;
