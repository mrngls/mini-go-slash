import { defineConfig } from '@playwright/test';

const addr = '127.0.0.1:18080';
const baseURL = 'http://' + addr;

export default defineConfig({
    testDir: './e2e',

    use: {
        baseURL,
        browserName: 'chromium',
        trace: 'retain-on-failure',
    },

    reporter: [['list'], ['html', { open: 'never' }]],

    webServer: {
        command: 'make build && ./bin/mini-go-slash -addr ' + addr,
        url: baseURL + '/',
        reuseExistingServer: false,
        timeout: 60_000,
    },
});
