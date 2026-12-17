import { expect, test, type Page } from '@playwright/test';

// What a buyer does in the browser up to the point where Google sign-in takes
// over. Google can't be scripted, so paying, the ticket QR and gate check-in
// run in the Go end-to-end suite (e2e/flow_test.go TestFlow, checkin_test.go
// TestCheckin) against the same services. Run after `make e2e`, which leaves
// published "E2E Konser" events behind.

// The first search hit that sells straight from its page (no waiting room).
async function openSellingEvent(page: Page) {
	await page.goto('/cari?q=E2E%20Konser');
	const hrefs = await page.locator('a.card.ev').evaluateAll((as) => as.map((a) => a.getAttribute('href')));
	expect(hrefs.length, 'no published event to test with: run `make e2e` first').toBeGreaterThan(0);
	for (const href of hrefs) {
		await page.goto(href!);
		if (await page.getByRole('button', { name: 'Masuk untuk beli' }).count()) return href!;
	}
	throw new Error('no event on sale without a waiting room: run `make e2e` first');
}

test('home searches by keyword', async ({ page }) => {
	await page.goto('/');
	await expect(page.getByRole('heading', { level: 1 })).toHaveText('Temukan acara seru di dekatmu');
	await page.getByRole('searchbox', { name: 'Cari acara' }).fill('E2E Konser');
	await page.getByRole('button', { name: 'Cari' }).click();
	await expect(page).toHaveURL(/\/cari\?q=E2E\+Konser/);
	await expect(page.getByText(/\d+ acara ditemukan/)).toBeVisible();
});

test('event page shows time, place and tickets', async ({ page }) => {
	await openSellingEvent(page);
	await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
	await expect(page.getByRole('heading', { name: 'Waktu dan tempat' })).toBeVisible();
	await expect(page.getByRole('complementary', { name: 'Tiket' })).toBeVisible();
	await expect(page.getByLabel(/Jumlah tiket/).first()).toBeVisible();
});

test('buying without an account asks to sign in, then comes back', async ({ page }) => {
	const href = await openSellingEvent(page);
	await page.getByRole('button', { name: 'Masuk untuk beli' }).first().click();
	await expect(page).toHaveURL(`/masuk?kembali=${encodeURIComponent(href)}`);
	await expect(page.getByRole('heading', { level: 1 })).toHaveText('Masuk dulu, yuk');
	await expect(page.getByRole('button', { name: 'Masuk dengan Google' })).toBeVisible();
});

for (const path of ['/tiket', '/pesanan', '/penyelenggara']) {
	test(`${path} needs an account`, async ({ page }) => {
		await page.goto(path);
		await expect(page).toHaveURL(`/masuk?kembali=${encodeURIComponent(path)}`);
	});
}

test('an unknown event is a friendly 404', async ({ page }) => {
	const res = await page.goto('/acara/tidak-ada-acara-ini');
	expect(res?.status()).toBe(404);
	await expect(page.getByText('Acara tidak ditemukan')).toBeVisible();
});
