import { randomUUID } from 'node:crypto';
import { expect, test } from '@playwright/test';

test('cycle de vie complet d’un raccourci', async ({ page, baseURL }) => {
    const alias = 'e2e-' + randomUUID();
    const initialURL = new URL('/?e2e=initial', baseURL).href;
    const updatedURL = new URL('/?e2e=updated', baseURL).href;
    const path = '/' + alias;
    const table = page.getByRole('table', { name: 'Raccourcis' });
    const shortcut = page.getByRole('link', { name: path, exact: true });
    const row = table.getByRole('row').filter({ has: shortcut });
    const rows = table.locator('tbody').getByRole('row');
    const emptyState = page.getByText('Aucun raccourci pour le moment.', { exact: true });

    await test.step('stockage initial vide', async () => {
        const response = await page.request.get('/api/links');
        await expect(response).toBeOK();
        expect(await response.json()).toEqual([]);

        await page.goto('/');
        await expect(emptyState).toBeVisible();
        await expect(table).toHaveCount(0);
    });

    await test.step('création, liste et redirection', async () => {
        await page.getByRole('button', { name: 'Créer un raccourci' }).click();
        await page.getByLabel('Alias', { exact: true }).fill(alias);
        await page.getByLabel('Destination', { exact: true }).fill(initialURL);
        await page.getByRole('button', { name: 'Créer', exact: true }).click();
        await expect(row).toHaveCount(1);
        await expect(row).toContainText(initialURL);
        await expect(rows).toHaveCount(1);
        await shortcut.click();
        await expect(page).toHaveURL(initialURL);
        await expect(row).toContainText(initialURL);
    });

    await test.step('modification, liste et nouvelle redirection', async () => {
        await row.getByRole('button', { name: 'Modifier' }).click();
        await expect(page.getByLabel('Alias', { exact: true })).toHaveValue(alias);
        await expect(page.getByLabel('Destination', { exact: true })).toHaveValue(initialURL);
        await page.getByLabel('Destination', { exact: true }).fill(updatedURL);
        await page.getByRole('button', { name: 'Enregistrer' }).click();
        await expect(row).toHaveCount(1);
        await expect(row).toContainText(updatedURL);
        await expect(row).not.toContainText(initialURL);
        await expect(rows).toHaveCount(1);
        await shortcut.click();
        await expect(page).toHaveURL(updatedURL);
        await expect(row).toContainText(updatedURL);
    });

    await test.step('suppression, liste et absence de redirection', async () => {
        await row.getByRole('button', { name: 'Supprimer' }).click();
        await expect(emptyState).toBeVisible();
        await expect(table).toHaveCount(0);

        await page.reload();
        await expect(emptyState).toBeVisible();
        await expect(table).toHaveCount(0);

        const response = await page.goto(path);
        expect(response?.status()).toBe(404);
        await expect(page).toHaveURL(new URL(path, baseURL).href);

        await page.goto('/');
        await expect(emptyState).toBeVisible();
        const listResponse = await page.request.get('/api/links');
        await expect(listResponse).toBeOK();
        expect(await listResponse.json()).toEqual([]);
    });
});
