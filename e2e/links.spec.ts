import { randomUUID } from 'node:crypto';
import { expect, test } from '@playwright/test';

test('crée et suit un raccourci', async ({ page, baseURL }) => {
    const alias = 'e2e-' + randomUUID();
    const destination = new URL('/?e2e=destination', baseURL).href;

    await page.goto('/');

    await page.getByLabel('Alias').fill(alias);
    await page.getByLabel('Destination').fill(destination);
    await page.getByRole('button', {
        name: 'Créer le raccourci'
    }).click();

    await expect(page.getByRole('status')).toHaveText('Raccourci créé.');

    const shortcut = page.getByRole('link', { name: '/' + alias });

    await expect(shortcut).toBeVisible();
    await shortcut.click();

    await expect(page).toHaveURL(destination);
});