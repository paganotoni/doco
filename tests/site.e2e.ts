import { describe, test } from '@e2e-dev/web';
import { expect } from 'e2e';

describe('Doco generated site', () => {
  test('search modal filters, navigates, and resets', async ({ app, browser, screen }) => {
    await app.open('/');

    await browser.keyboard.press('Control+k');
    await expect.poll(() => browser.evaluate<boolean>('document.querySelector("#search").open')).toBe(true);
    await expect
      .poll(() => browser.evaluate<number>('document.querySelectorAll("#search-results a").length'))
      .toBe(3);

    await browser.locator('#search-input').fill('GIRAFFES');
    await expect
      .poll(() => browser.evaluate<number>('document.querySelectorAll("#search-results a").length'))
      .toBe(2);
    await expect
      .poll(() => browser.evaluate<string>('document.querySelector("#search-results mark")?.textContent ?? ""'))
      .toBe('giraffes');
    await expect
      .poll(() => browser.evaluate<string>('document.querySelector("#search-results a.selected b")?.textContent ?? ""'))
      .toBe('Other');

    await browser.keyboard.press('ArrowDown');
    await expect
      .poll(() => browser.evaluate<string>('document.querySelector("#search-results a.selected b")?.textContent ?? ""'))
      .toBe('Hidden');

    await browser.keyboard.press('ArrowDown');
    await browser.keyboard.press('ArrowUp');
    await expect
      .poll(() => browser.evaluate<string>('document.querySelector("#search-results a.selected b")?.textContent ?? ""'))
      .toBe('Other');

    await browser.keyboard.press('Enter');
    await expect(browser).toHaveURL(/\/other\.html$/);

    await browser.locator('#search-button').click();
    await browser.locator('#search-input').fill('qqqq');
    await expect(browser.locator('#search-results .empty')).toBeVisible();

    await browser.keyboard.press('Escape');
    await expect.poll(() => browser.evaluate<boolean>('document.querySelector("#search").open')).toBe(false);

    await browser.locator('#search-button').click();
    await expect.poll(() => browser.evaluate<boolean>('document.querySelector("#search").open')).toBe(true);
    await expect(browser.locator('#search-input')).toHaveValue('');

    await screen.tapAt({ x: 10, y: 500 });
    await expect.poll(() => browser.evaluate<boolean>('document.querySelector("#search").open')).toBe(false);
  });

  test('theme toggle persists and follows system preference', async ({ app, browser }) => {
    const light = 'rgb(252, 252, 255)';
    const dark = 'rgb(18, 19, 36)';
    const bg = () => browser.evaluate<string>('getComputedStyle(document.body).backgroundColor');

    await app.open('/');
    await expect.poll(bg).toBe(light);

    await browser.locator('#theme-button').click();
    await expect.poll(bg).toBe(dark);

    await app.open('/other.html');
    await expect.poll(bg).toBe(dark);

    await browser.locator('#theme-button').click();
    await expect.poll(bg).toBe(light);

    await browser.evaluate('localStorage.clear()');
    await browser.emulateMedia({ colorScheme: 'dark' });
    await browser.reload();
    await expect.poll(bg).toBe(dark);
  });

  test('copy buttons copy code without prompt and full page markdown', async ({ app, browser }) => {
    await app.open('/');

    await browser.locator('.code button').click();
    await expect(browser.locator('.code button')).toHaveText('Copied');
    const codeText = await browser.evaluate<string>('navigator.clipboard.readText()');
    expect(codeText.trim()).toBe('echo hello');
    await expect(browser.locator('.code button')).toHaveText('Copy');

    await browser.locator('#copy-page').click();
    await expect(browser.locator('#copy-page')).toHaveText('Copied');
    const pageText = await browser.evaluate<string>('navigator.clipboard.readText()');
    expect(pageText.startsWith('# Home\n\nIntro text.')).toBe(true);
    expect(pageText).toContain('$ echo hello');
  });

  test('table of contents highlights sections and adapts to narrow viewports', async ({ app, browser }) => {
    await app.open('/');

    await expect
      .poll(() =>
        browser.evaluate<string>(
          '[...document.querySelectorAll(".page > .toc a")].map(a => a.textContent).join(",")',
        ),
      )
      .toBe('First part,Second part');
    await expect
      .poll(() => browser.evaluate<string>('document.querySelector(".page > .toc a.on")?.textContent ?? ""'))
      .toBe('First part');

    await browser.locator('.page > .toc a[href="#second-part"]').click();
    await expect
      .poll(() => browser.evaluate<string>('document.querySelector(".page > .toc a.on")?.textContent ?? ""'))
      .toBe('Second part');

    await browser.setViewport({ width: 1100, height: 800 });
    await app.open('/');
    await expect(browser.locator('.page > .toc')).toBeHidden();
    await expect(browser.locator('#toc-button')).toBeVisible();

    await browser.locator('#toc-button').click();
    await expect(browser.locator('#toc-list')).toBeVisible();
    await browser.locator('#toc-list a[href="#second-part"]').click();
    await expect(browser.locator('#toc-list')).toBeHidden();
    await expect(browser).toHaveURL(/#second-part$/);

    await app.open('/other.html');
    await expect(browser.locator('#toc-button')).toBeHidden();
  });

  test('sidebar expands collapsed sections and marks active page', async ({ app, browser }) => {
    await app.open('/');

    await expect(browser.locator('#sidebar')).toBeVisible();
    await expect(browser.locator('#menu-button')).toBeHidden();
    await expect(browser.locator('#sidebar a[href="/guides/hidden.html"]')).toBeHidden();

    await browser.locator('#sidebar summary').click();
    await browser.locator('#sidebar a[href="/guides/hidden.html"]').click();
    await expect(browser).toHaveURL(/\/guides\/hidden\.html$/);
    await expect(browser.locator('#sidebar a[aria-current="page"]')).toHaveText('Hidden');
  });

  test('mobile menu opens, closes, navigates, and avoids horizontal overflow', async ({ app, browser, screen }) => {
    await browser.setViewport({ width: 500, height: 900 });
    await app.open('/');

    await expect(browser.locator('#sidebar')).toBeHidden();
    await expect(browser.locator('#menu-button')).toBeVisible();

    await browser.locator('#menu-button').click();
    await expect(browser.locator('#sidebar')).toBeVisible();
    await browser.keyboard.press('Escape');
    await expect(browser.locator('#sidebar')).toBeHidden();

    await browser.locator('#menu-button').click();
    await expect(browser.locator('#sidebar')).toBeVisible();
    await screen.tapAt({ x: 480, y: 500 });
    await expect(browser.locator('#sidebar')).toBeHidden();

    await browser.locator('#menu-button').click();
    await browser.locator('#sidebar nav a[href="/other.html"]').click();
    await expect(browser).toHaveURL(/\/other\.html$/);

    await app.open('/');
    await expect
      .poll(() => browser.evaluate<boolean>('document.documentElement.scrollWidth <= window.innerWidth'))
      .toBe(true);
  });

  test('content renders year, syntax highlighting, bundled fonts, image zoom, and responsive announcement', async ({
    app,
    browser,
  }) => {
    await app.open('/');

    const year = new Date().getFullYear();
    await expect(browser.locator('#copy')).toHaveText(`© ${year} E2E`);

    await expect
      .poll(() => browser.evaluate<boolean>('document.querySelector(".code code").classList.contains("hljs")'))
      .toBe(true);
    await expect(browser.locator('.code .lang')).toHaveText('sh');

    for (const family of ['Outfit', 'Source Sans 3', 'JetBrains Mono', 'Material Symbols Outlined']) {
      await expect
        .poll(() =>
          browser.evaluate<boolean>(
            `[...document.fonts].some(f => f.family.replaceAll('"', "") === ${JSON.stringify(family)} && f.status === "loaded")`,
          ),
        )
        .toBe(true);
    }

    await browser.locator('#htmlcontainer img').click();
    await expect.poll(() => browser.evaluate<boolean>('document.querySelector("#zoom").open')).toBe(true);
    await browser.locator('#zoom').click();
    await expect.poll(() => browser.evaluate<boolean>('document.querySelector("#zoom").open')).toBe(false);

    await expect(browser.locator('.announcement')).toBeVisible();
    await browser.setViewport({ width: 1100, height: 800 });
    await expect(browser.locator('.announcement')).toBeHidden();
  });
});
