// Keys a menu handled are the menu's (spec/ui.md 5.14), in a real browser: a menu opened from a text field or an
// editor takes focus, so the arrows and Escape reach it, gives focus back when it closes, and Escape stops at the
// menu. Escape in a row's menu in the immersive shell closes the menu and does not also go back. A menu opened from
// an entry of the last one shows on screen, as a sheet on a phone too.
import { expect, test, type Locator, type Page } from '@playwright/test';

const isPhone = (name: string) => name.startsWith('mobile');

const open = async (page: Page, hash: string) => {
  await page.goto(`/playground/${hash}`);
  await expect(page.locator('.pg')).toBeVisible();
};
const menusPage = (page: Page) => open(page, '#/part/sparrow.context-menu%401');
const demo = (page: Page, title: string) => page.locator('.pg-demo', { has: page.getByRole('heading', { name: title, exact: true }) });

/** Counts the Escape key events that reach the window. */
async function watchEscape(page: Page): Promise<() => Promise<number>> {
  await page.evaluate(() => {
    const w = window as unknown as { __esc: number };
    w.__esc = 0;
    window.addEventListener('keydown', (e) => e.key === 'Escape' && w.__esc++);
  });
  return () => page.evaluate(() => (window as unknown as { __esc: number }).__esc);
}

/** Holds a finger on the middle of an element for `ms`. */
async function longPress(page: Page, el: Locator, ms = 800): Promise<void> {
  await el.scrollIntoViewIfNeeded();
  const box = (await el.boundingBox())!;
  const point = { x: Math.round(box.x + Math.min(box.width / 2, 60)), y: Math.round(box.y + box.height / 2) };
  const cdp = await page.context().newCDPSession(page);
  await cdp.send('Input.dispatchTouchEvent', { type: 'touchStart', touchPoints: [point] });
  await page.waitForTimeout(ms);
  await cdp.send('Input.dispatchTouchEvent', { type: 'touchEnd', touchPoints: [] });
}

const inViewport = async (page: Page, el: Locator) => {
  const b = (await el.boundingBox())!;
  const v = page.viewportSize()!;
  return b.y >= 0 && b.x >= 0 && b.y + b.height <= v.height + 1 && b.x + b.width <= v.width + 1;
};

test('an editor’s point menu takes focus from the text, and Escape closes only it', async ({ page }) => {
  await menusPage(page);
  const editor = demo(page, 'An editor’s own menu').locator('[data-demo="editor"]');
  await editor.click();
  const escapes = await watchEscape(page);
  await page.keyboard.press('Shift+F10');
  const m = page.getByRole('menu', { name: 'Editor actions' });
  await expect(m).toBeVisible();
  await expect.poll(() => m.evaluate((el) => el.contains(document.activeElement))).toBe(true);
  await page.keyboard.press('ArrowDown');
  await expect(m.getByRole('menuitem', { name: 'Bold' })).toBeFocused();
  await page.keyboard.press('Escape');
  await expect(m).toHaveCount(0);
  await expect(editor).toBeFocused();
  expect(await escapes()).toBe(0);
  // The text still takes typing.
  await page.keyboard.type('x');
  await expect(editor).toContainText('x');
});

test('a text field’s menu takes focus, moves with the arrows and hands focus back on Escape', async ({ page }) => {
  await menusPage(page);
  const field = demo(page, 'Text').getByRole('textbox', { name: 'Name', exact: true });
  await field.focus();
  const escapes = await watchEscape(page);
  await page.keyboard.press('Shift+F10');
  const m = page.locator('[data-part="context-menu"][role="menu"]');
  await expect(m).toHaveAttribute('aria-label', 'Edit');
  await expect.poll(() => m.evaluate((el) => el.contains(document.activeElement))).toBe(true);
  const focusedLabel = () => page.evaluate(() => document.activeElement?.textContent ?? '');
  const before = await focusedLabel();
  await page.keyboard.press('ArrowDown');
  await expect.poll(focusedLabel).not.toBe(before);
  await page.keyboard.press('Escape');
  await expect(m).toHaveCount(0);
  await expect(field).toBeFocused();
  expect(await escapes()).toBe(0);
});

test('a menu opened from an entry of the last one shows on screen', async ({ page }, info) => {
  await menusPage(page);
  const editor = demo(page, 'An editor’s own menu').locator('[data-demo="editor"]');
  if (isPhone(info.project.name)) await longPress(page, editor);
  else await editor.click({ button: 'right' });
  const first = page.getByRole('menu', { name: 'Editor actions' });
  await expect(first.getByRole('menuitem', { name: 'Turn into…' })).toBeVisible();
  if (isPhone(info.project.name)) await expect(first).toHaveAttribute('data-presentation', 'sheet');
  await first.getByRole('menuitem', { name: 'Turn into…' }).click();
  const heading = page.getByRole('menuitem', { name: 'Heading' });
  await expect(heading).toBeVisible();
  await expect(page.getByRole('menuitem', { name: 'Turn into…' })).toHaveCount(0);
  // Wait out the opening animation, then check it sits in the window.
  await page.waitForTimeout(500);
  expect(await inViewport(page, page.getByRole('menu', { name: 'Editor actions' }))).toBe(true);
  await heading.click();
  const toast = page.locator('[data-part="toast"]', { hasText: 'Turned into a heading' });
  await expect(toast).toBeVisible();
  await expect(toast).toHaveCount(0, { timeout: 10_000 });
  // And again: a fresh menu each time.
  if (isPhone(info.project.name)) await longPress(page, editor);
  else await editor.click({ button: 'right' });
  await page.getByRole('menuitem', { name: 'Turn into…' }).click();
  await page.waitForTimeout(500);
  expect(await inViewport(page, page.getByRole('menu', { name: 'Editor actions' }))).toBe(true);
});

test('Escape in a row’s menu in the immersive shell closes the menu and stays put', async ({ page }, info) => {
  await open(page, '#/shell/immersive');
  await page.locator('.pg-shell .sp-imm-tile', { hasText: 'Machines' }).first().click();
  const row = page.locator('.pg-shell .sp-imm-rows [data-part="list-row"]', { hasText: 'build-01' });
  await expect(row).toBeVisible();
  if (isPhone(info.project.name)) await longPress(page, row);
  else await row.click({ button: 'right' });
  const m = page.locator('[data-part="context-menu"][role="menu"]');
  await expect(m).toBeVisible();
  await page.keyboard.press('Escape');
  await expect(m).toHaveCount(0);
  await page.waitForTimeout(200);
  // Still at Machines: the Escape that closed the menu did not also go back.
  await expect(row).toBeVisible();
  await expect(page.locator('.pg-shell .sp-imm-tile', { hasText: 'Machines' })).toHaveCount(0);
});
