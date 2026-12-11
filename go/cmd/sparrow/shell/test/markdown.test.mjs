// CommonMark as data, and never raw HTML (sparrow.views.descriptions.media_types).
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { test } from 'node:test'
import { markdown } from '../view.js'

const text = (t) => ({ t: 'text', text: t })
const p = (...c) => ({ t: 'p', c })

test('headings, paragraphs, emphasis and code are blocks and inlines of plain data', () => {
  assert.deepEqual(markdown('# Title\n\nSome *em*, **strong**, ***both*** and `code`.'), [
    { t: 'h', level: 1, c: [text('Title')] },
    p(text('Some '), { t: 'em', c: [text('em')] }, text(', '), { t: 'strong', c: [text('strong')] }, text(', '), { t: 'em', c: [{ t: 'strong', c: [text('both')] }] }, text(' and '), { t: 'code', text: 'code' }, text('.')),
  ])
  assert.deepEqual(markdown('Setext\n===\n\nsub\n---'), [{ t: 'h', level: 1, c: [text('Setext')] }, { t: 'h', level: 2, c: [text('sub')] }])
  assert.deepEqual(markdown('one  \ntwo\\\nthree'), [p(text('one'), { t: 'br' }, text('two'), { t: 'br' }, text('three'))])
  assert.deepEqual(markdown('snake_case and \\*literal\\* &amp; ~~gone~~'), [p(text('snake_case and *literal* & '), { t: 'del', c: [text('gone')] })])
})

test('lists nest, number from where they start, and are loose when a blank line is between items', () => {
  const [ul] = markdown('- one\n- two\n  - nested\n- three')
  assert.deepEqual([ul.t, ul.tight, ul.items.length], ['ul', true, 3])
  assert.deepEqual(ul.items[1].map((b) => b.t), ['p', 'ul'])
  const [ol] = markdown('3. a\n4. b\n\n5. c')
  assert.deepEqual([ol.t, ol.start, ol.tight, ol.items.length], ['ol', 3, false, 3])
  assert.deepEqual(markdown('para\n- a\n- b').map((b) => b.t), ['p', 'ul']) // a list ends a paragraph
})

test('quotes, fenced and indented code, and rules', () => {
  assert.deepEqual(markdown('> quoted\n> text\n\nafter'), [{ t: 'quote', c: [p(text('quoted\ntext'))] }, p(text('after'))])
  assert.deepEqual(markdown('```js\nlet x = <b>1</b>\n```\n\n    indented\n\n---'), [{ t: 'code', lang: 'js', text: 'let x = <b>1</b>' }, { t: 'code', text: 'indented' }, { t: 'hr' }])
  assert.deepEqual(markdown(''), [])
})

test('links and images keep only addresses a renderer may open or show', () => {
  const [para] = markdown('[a](https://example.com "T") ![alt](https://example.com/a.png) <https://example.org/x> [mail](mailto:me@example.com)')
  assert.deepEqual(para.c.filter((n) => n.t !== 'text'), [
    { t: 'a', href: 'https://example.com/', title: 'T', c: [text('a')] },
    { t: 'img', src: 'https://example.com/a.png', alt: 'alt' },
    { t: 'a', href: 'https://example.org/x', c: [text('https://example.org/x')] },
    { t: 'a', href: 'mailto:me@example.com', c: [text('mail')] },
  ])
})

test('raw HTML stays text, and a script address is no link and no image', () => {
  const unsafe = '<script>alert(1)</script> [x](javascript:alert(1)) ![y](javascript:alert(2)) <javascript:alert(3)> [z](data:text/html;base64,AAAA) <img src=x onerror=alert(4)>'
  const [para] = markdown(unsafe)
  assert.deepEqual(para.c.map((n) => n.t), ['text'])
  assert.equal(para.c[0].text, '<script>alert(1)</script> x y <javascript:alert(3)> z <img src=x onerror=alert(4)>')
  assert.deepEqual(markdown('<div onclick="x()">\nhi\n</div>').map((b) => b.t), ['p'])
})

test('view.d.ts and nav.d.ts declare every export of view.js and nav.js', () => {
  const names = (file, re) => [...readFileSync(new URL(file, import.meta.url), 'utf8').matchAll(re)].map((m) => m[1])
  for (const f of ['view', 'nav']) {
    const js = names(`../${f}.js`, /^export (?:async )?(?:function\*?|const) (\w+)/gm)
    const ts = names(`../${f}.d.ts`, /^export (?:function|const) (\w+)/gm)
    assert.deepEqual(js.sort(), ts.sort(), f)
  }
})
