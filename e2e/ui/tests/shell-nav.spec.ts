// Navigation in the shells (spec/ui.md 5): the shell draws the trail, the lenses and the history for every module
// place, from the nav model; a module's view draws none of it. The fake hub's People place has three root views.
import { expect, test, type Page } from '@playwright/test';

const isPhone = (name: string) => name.startsWith('mobile');

const open = async (page: Page, hash: string) => {
  await page.goto(`/playground/${hash}`);
  await expect(page.locator('.pg')).toBeVisible();
};

test('the console draws the trail, lenses and history in its head; lens keys, drill, back and forward', async ({ page }, info) => {
  test.skip(isPhone(info.project.name), 'a phone gets the immersive shell');
  await open(page, '#/shell/console');
  const shell = page.locator('.pg-shell');
  const head = shell.locator('.sp-main__head');
  const trail = head.locator('[data-part="trail"]');
  const lenses = head.locator('[data-part="lens-switch"]');

  await shell.locator('.sp-side__label', { hasText: 'Machines' }).click();
  await expect(trail.locator('.sp-trail__here .sp-trail__label')).toHaveText('Machines');
  // No bar of the place's own: no back button, trail or commands menu over the view.
  await expect(shell.locator('.sp-area .sp-trail, .sp-area [aria-label="Commands"], .sp-area [aria-label="Back"]')).toHaveCount(0);
  await expect(lenses).toHaveCount(0);

  await shell.locator('.sp-side__label', { hasText: 'People' }).click();
  await expect(lenses).toBeVisible();
  await expect(lenses.locator('[data-checked]')).toHaveText('People');

  // Ctrl+2 puts the second lens on.
  await page.locator('body').click({ position: { x: 700, y: 400 } });
  await page.keyboard.press('Control+2');
  await expect(lenses.locator('[data-checked]')).toHaveText('Groups');
  await expect(trail.locator('.sp-trail__view')).toHaveText('Groups');

  // A group drills in under the lens; the stepper walks the groups, back and forward walk the history.
  await shell.locator('.sp-area').getByText('Operations').click();
  await expect(trail.locator('.sp-trail__here .sp-trail__label')).toHaveText('Operations');
  await expect(head.locator('[data-part="stepper"]')).toContainText('1 of 3');
  await expect(shell.locator('.sp-area__tabs [role="tab"]')).toHaveCount(2);
  await page.keyboard.press('Alt+ArrowDown');
  await expect(trail.locator('.sp-trail__here .sp-trail__label')).toHaveText('Developers');
  await head.getByRole('button', { name: 'Back', exact: true }).click();
  await expect(trail.locator('.sp-trail__here .sp-trail__label')).toHaveText('People');
  await expect(lenses.locator('[data-checked]')).toHaveText('Groups');
  await page.keyboard.press('Control+]');
  await expect(trail.locator('.sp-trail__here .sp-trail__label')).toHaveText('Developers');

  // Each lens keeps the drill under it: Grants and back to Groups returns to the group.
  await page.keyboard.press('Control+3');
  await expect(trail.locator('.sp-trail__here .sp-trail__label')).toHaveText('People');
  await expect(trail.locator('.sp-trail__view')).toHaveText('Grants');
  await lenses.getByText('Groups').click();
  await expect(trail.locator('.sp-trail__here .sp-trail__label')).toHaveText('Developers');

  // The palette lists the lenses under ":".
  await page.keyboard.press('Control+Shift+P');
  await page.keyboard.type(':');
  const palette = page.locator('[data-part="command-palette"]');
  await expect(palette.getByText('Grants')).toBeVisible();
  await palette.getByText('People', { exact: true }).click();
  await expect(lenses.locator('[data-checked]')).toHaveText('People');

  // The choice is remembered: leaving the place and coming back opens the same lens.
  await page.keyboard.press('Control+2');
  await shell.locator('.sp-side__label', { hasText: 'Machines' }).click();
  await shell.locator('.sp-side__label', { hasText: 'People' }).click();
  await expect(lenses.locator('[data-checked]')).toHaveText('Groups');
});

test('on a phone the place lenses take the width, and a drill goes back with the back button', async ({ page }, info) => {
  test.skip(!isPhone(info.project.name), 'phones only');
  await open(page, '#/shell/immersive');
  await page.locator('.sp-imm-tile', { hasText: 'People' }).click();
  const lenses = page.locator('.sp-imm-lenses [data-part="lens-switch"]');
  await expect(lenses).toBeVisible();
  const box = (await lenses.boundingBox())!;
  const stage = (await page.locator('.sp-imm-col').boundingBox())!;
  expect(box.width).toBeGreaterThan(stage.width - 48);
  const item = lenses.locator('.sp-segmented__item', { hasText: 'Groups' });
  expect((await item.boundingBox())!.height).toBeGreaterThanOrEqual(44);
  await item.click();
  await expect(lenses.locator('[data-checked]')).toHaveText('Groups');
  await page.getByText('Operations').click();
  await expect(page.locator('.sp-imm__title')).toContainText('Operations');
  await page.locator('.sp-imm__back').click();
  await expect(lenses.locator('[data-checked]')).toHaveText('Groups');
  await expect(page.getByText('Operations')).toBeVisible();
});
