import { expect, test, type Page } from '@playwright/test';

const isPhone = (name: string) => name.startsWith('mobile');

const open = async (page: Page, hash: string) => {
  await page.goto(`/playground/${hash}`);
  await expect(page.locator('.pg')).toBeVisible();
};

test('every part page draws its demos and props', async ({ page }) => {
  await open(page, '#/');
  const hrefs = await page.locator('a.pg-tile').evaluateAll((as) => as.map((a) => a.getAttribute('href')!));
  expect(hrefs.length).toBeGreaterThan(20);
  const errors: string[] = [];
  page.on('pageerror', (e) => errors.push(e.message));
  for (const href of hrefs) {
    await page.evaluate((h) => (location.hash = h), href);
    const name = decodeURIComponent(href.replace('#/part/', ''));
    await expect(page.locator(`[data-page="${name}"] .pg-demo`).first(), name).toBeVisible();
  }
  expect(errors).toEqual([]);
});

test('a phone gets data-phone, and a desktop window does not', async ({ page }, info) => {
  await open(page, '#/');
  expect(await page.evaluate(() => document.documentElement.hasAttribute('data-phone'))).toBe(isPhone(info.project.name));
});

test('menus and dialogs are bottom sheets on a phone', async ({ page }, info) => {
  await open(page, '#/part/sparrow.menu%401');
  await page.locator('[data-page="sparrow.menu@1"] [data-part="menu"]').first().click();
  const menu = page.locator('.sp-menu');
  await expect(menu).toBeVisible();
  await expect(menu).toHaveAttribute('data-presentation', isPhone(info.project.name) ? 'sheet' : /^(?!sheet$).*/);
  await page.keyboard.press('Escape');

  await open(page, '#/part/sparrow.dialog%401');
  await page.getByRole('button', { name: 'Open md' }).click();
  const dialog = page.getByRole('dialog');
  await expect(dialog).toBeVisible();
  if (isPhone(info.project.name)) {
    await expect(dialog).toHaveAttribute('data-presentation', 'sheet');
    const box = (await dialog.boundingBox())!;
    const vp = page.viewportSize()!;
    expect(Math.round(box.y + box.height)).toBeGreaterThanOrEqual(vp.height - 1);
    expect(Math.round(box.width)).toBe(vp.width);
  }
});

test('fields use 16px text on a phone, so Safari does not zoom', async ({ page }, info) => {
  test.skip(!isPhone(info.project.name), 'phones only');
  await open(page, '#/part/sparrow.field.text%401');
  const size = await page.locator('[data-page] [data-part="text-field"] input').first().evaluate((el) => getComputedStyle(el).fontSize);
  expect(parseFloat(size)).toBeGreaterThanOrEqual(16);
});

test('the immersive shell on a phone: bottom bar, back button, and room for content', async ({ page }, info) => {
  test.skip(!isPhone(info.project.name), 'phones only');
  await open(page, '#/shell/immersive');
  const bar = page.locator('.sp-imm-tabbar');
  await expect(bar).toBeVisible();
  await expect(page.locator('.sp-imm__back')).toHaveCount(0);

  await page.locator('.sp-imm-tile', { hasText: 'Machines' }).click();
  await expect(page.locator('.sp-imm__back')).toBeVisible();
  await expect(page.locator('.sp-imm-place h2', { hasText: 'Machines' })).toBeVisible();

  // The bars at the top and the bottom leave most of the screen to the content (kit/phone.ts PHONE_BOUNDS).
  const vp = page.viewportSize()!;
  const top = (await page.locator('.sp-imm__top').boundingBox())!.height;
  const bottom = (await bar.boundingBox())!.height;
  expect((top + bottom) / vp.height).toBeLessThanOrEqual(0.14);

  await page.locator('.sp-imm__back').click();
  await expect(page.locator('.sp-imm-tile', { hasText: 'Machines' })).toBeVisible();
});

test('the theme and the accent change the parts', async ({ page }, info) => {
  test.skip(isPhone(info.project.name), 'the settings bar is the same on a phone');
  await open(page, '#/part/sparrow.button%401');
  await page.getByRole('radio', { name: 'Light', exact: true }).click();
  expect(await page.evaluate(() => document.documentElement.dataset.theme)).toBe('light');
  await page.locator('input[type="color"]').fill('#3366ff');
  // toHaveCSS waits out the button's colour transition.
  await expect(page.locator('[data-part="button"][data-variant="primary"]').first()).toHaveCSS('background-color', 'rgb(51, 102, 255)');
});

test('both shells run on the fake hub', async ({ page }) => {
  await open(page, '#/shell/console');
  await expect(page.locator('.pg-shell .sp-nav__text', { hasText: 'Machines' }).first()).toBeAttached();
  await open(page, '#/shell/immersive');
  await expect(page.locator('.sp-imm-tile', { hasText: 'Projects' })).toBeVisible();
});

test('a tag typed and entered becomes a chip, and its list is a sheet on a phone', async ({ page }, info) => {
  await open(page, '#/part/sparrow.tag-input%401');
  const field = page.getByRole('combobox', { name: 'Labels' });
  await field.click();
  await page.keyboard.type('edge');
  const list = page.locator('[data-slot="combobox-content"][data-open]');
  await expect(list).toBeVisible();
  if (isPhone(info.project.name)) await expect(list).toHaveAttribute('data-presentation', 'sheet');
  else await expect(list).not.toHaveAttribute('data-presentation', 'sheet');
  await page.keyboard.press('Enter');
  await expect(page.locator('[data-page="sparrow.tag-input@1"] .sp-chip', { hasText: 'edge' })).toBeVisible();
  await expect(page.getByRole('button', { name: 'Remove edge' })).toBeAttached();
});

test('switches and the calendar grow on a phone', async ({ page }, info) => {
  await open(page, '#/part/sparrow.switch%401');
  const sw = (await page.getByRole('switch', { name: 'Start with the host' }).boundingBox())!;
  expect(Math.round(sw.width)).toBe(isPhone(info.project.name) ? 44 : 28);

  await open(page, '#/part/sparrow.date-picker%401');
  await page.getByRole('button', { name: 'Choose a date' }).click();
  const calendar = page.locator('.sp-calendar');
  await expect(calendar).toBeVisible();
  if (isPhone(info.project.name)) await expect(calendar).toHaveAttribute('data-presentation', 'sheet');
  else await expect(calendar).not.toHaveAttribute('data-presentation', 'sheet');
});
