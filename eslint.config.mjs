import js from '@eslint/js';
import { defineConfig } from 'eslint/config';
import tseslint from 'typescript-eslint';
import reactHooks from 'eslint-plugin-react-hooks';

export default defineConfig([
    {
        files: ['frontend/**/*.{ts,tsx}', 'e2e/**/*.ts', 'playwright.config.ts'],
        extends: [js.configs.recommended, tseslint.configs.recommended],
    },
    {
        files: ['frontend/src/**/*.{ts,tsx}'],
        extends: [reactHooks.configs.flat.recommended],
    },
]);
