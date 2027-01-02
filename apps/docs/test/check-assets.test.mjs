// The no-third-party-assets gate (T-02-22). Each case builds a throwaway out/
// tree and runs the real gate over it, including the command-line entry the
// build uses, so a seeded violation proves the gate fails the build.
import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { mkdir, mkdtemp, rm, writeFile } from 'node:fs/promises'
import os from 'node:os'
import path from 'node:path'
import test from 'node:test'
import { fileURLToPath } from 'node:url'
import { checkAssets } from '../scripts/check-assets.mjs'

const script = fileURLToPath(new URL('../scripts/check-assets.mjs', import.meta.url))

// Write `files` (relative path -> text) into a fresh directory and return it.
async function fixture(files) {
  const dir = await mkdtemp(path.join(os.tmpdir(), 'check-assets-'))
  for (const [rel, text] of Object.entries(files)) {
    const file = path.join(dir, rel)
    await mkdir(path.dirname(file), { recursive: true })
    await writeFile(file, text)
  }
  return dir
}

async function violations(files) {
  const dir = await fixture(files)
  try {
    return await checkAssets(dir)
  } finally {
    await rm(dir, { recursive: true, force: true })
  }
}

const page = (body) => `<!DOCTYPE html><html><head></head><body>${body}</body></html>`

test('an external script is reported with its file and URL', async () => {
  const found = await violations({
    'a/page.html': page('<script src="https://cdn.example/x.js"></script>')
  })
  assert.deepEqual(found, [{ file: 'a/page.html', url: 'https://cdn.example/x.js' }])
})

test('a protocol-relative stylesheet link is reported', async () => {
  const found = await violations({
    'index.html': page('<link rel="stylesheet" href="//fonts.example/a.css"/>')
  })
  assert.deepEqual(found, [{ file: 'index.html', url: '//fonts.example/a.css' }])
})

test('external img, iframe, source, video, audio, embed and track are reported', async () => {
  const found = await violations({
    'index.html': page(
      [
        '<img src="http://img.example/a.png">',
        "<iframe src='https://frame.example/'></iframe>",
        '<video src="https://v.example/a.mp4" poster="https://v.example/p.png"></video>',
        '<audio><source src="https://a.example/a.mp3"></audio>',
        '<embed src="https://e.example/x">',
        '<video><track src="https://t.example/x.vtt"></video>'
      ].join('')
    )
  })
  assert.deepEqual(
    found.map((v) => v.url).sort(),
    [
      'http://img.example/a.png',
      'https://a.example/a.mp3',
      'https://e.example/x',
      'https://frame.example/',
      'https://t.example/x.vtt',
      'https://v.example/a.mp4',
      'https://v.example/p.png'
    ]
  )
})

test('an external srcset candidate is reported', async () => {
  const found = await violations({
    'index.html': page('<img src="/a.png" srcset="/a.png 1x, https://img.example/b.png 2x">')
  })
  assert.deepEqual(found, [{ file: 'index.html', url: 'https://img.example/b.png' }])
})

test('preconnect, preload and icon links are reported; so is an external base', async () => {
  const found = await violations({
    'index.html': page(
      [
        '<link rel="preconnect" href="https://fonts.example">',
        '<link rel="preload" as="font" href="https://fonts.example/f.woff2" crossorigin>',
        '<link rel="icon" href="https://i.example/favicon.ico">',
        '<base href="https://b.example/">'
      ].join('')
    )
  })
  assert.equal(found.length, 4)
})

test('CSS @import and url() with an external host are reported', async () => {
  const found = await violations({
    'index.html': page('<p>css fixture</p>'),
    '_next/static/css/a.css': [
      "@import url(https://x.example/a.css);",
      '@import "//y.example/b.css";',
      "@font-face{src:url(http://z.example/font.woff2) format('woff2')}",
      '.ok{background:url(/_next/static/media/a.png)}',
      '.data{background:url("data:image/png;base64,AAAA")}'
    ].join('\n')
  })
  assert.deepEqual(
    found.map((v) => v.url).sort(),
    ['//y.example/b.css', 'http://z.example/font.woff2', 'https://x.example/a.css']
  )
  assert.ok(found.every((v) => v.file === '_next/static/css/a.css'))
})

test('an inline <style> block is scanned as CSS', async () => {
  const found = await violations({
    'index.html': page('<style>@import url("https://s.example/s.css");</style>')
  })
  assert.deepEqual(found, [{ file: 'index.html', url: 'https://s.example/s.css' }])
})

test('anchors, canonical links and same-origin assets pass', async () => {
  const found = await violations({
    'index.html': page(
      [
        '<a href="https://github.com/stain-win/gaia/issues/new">Report a broken link on GitHub</a>',
        '<link rel="canonical" href="https://stain-win.github.io/">',
        '<link rel="stylesheet" href="/_next/static/css/a.css">',
        '<link rel="alternate" href="https://stain-win.github.io/index.md">',
        '<script src="/_next/static/chunks/a.js" async=""></script>',
        '<img src="data:image/gif;base64,R0lGOD">',
        '<img src="/relative.png"><img src="./also.png">'
      ].join('')
    ),
    '_next/static/css/a.css': '.a{background:url(/_next/static/media/a.png)}'
  })
  assert.deepEqual(found, [])
})

test('markup inside an inline script body is data, not an asset reference', async () => {
  const found = await violations({
    'index.html': page(
      '<script>self.__next_f.push([1,"<img src=\\"https://x.example/a.png\\">"])</script>'
    )
  })
  assert.deepEqual(found, [])
})

test('a > inside a quoted attribute value does not hide a later attribute', async () => {
  const found = await violations({
    'index.html': page('<script title="a>b" src="https://cdn.example/x.js"></script>')
  })
  assert.deepEqual(found, [{ file: 'index.html', url: 'https://cdn.example/x.js' }])
})

test('script mode exits 1 and prints the file and URL for a seeded violation', async () => {
  const dir = await fixture({
    'index.html': page('<script src="https://cdn.example/x.js"></script>'),
    'ok.html': page('<p>fine</p>')
  })
  try {
    const run = spawnSync(process.execPath, [script, dir], { encoding: 'utf8' })
    assert.equal(run.status, 1)
    assert.match(run.stdout + run.stderr, /index\.html: https:\/\/cdn\.example\/x\.js/)
  } finally {
    await rm(dir, { recursive: true, force: true })
  }
})

test('script mode exits 0 on a clean tree', async () => {
  const dir = await fixture({ 'index.html': page('<a href="https://github.com/x">x</a>') })
  try {
    const run = spawnSync(process.execPath, [script, dir], { encoding: 'utf8' })
    assert.equal(run.status, 0, run.stdout + run.stderr)
  } finally {
    await rm(dir, { recursive: true, force: true })
  }
})

test('script mode fails on a missing or empty output directory instead of passing vacuously', async () => {
  const empty = await mkdtemp(path.join(os.tmpdir(), 'check-assets-empty-'))
  try {
    for (const dir of [empty, path.join(empty, 'missing')]) {
      const run = spawnSync(process.execPath, [script, dir], { encoding: 'utf8' })
      assert.equal(run.status, 1, `${dir}: ${run.stdout}${run.stderr}`)
    }
  } finally {
    await rm(empty, { recursive: true, force: true })
  }
})

// Forms a browser resolves to another host although they do not look like
// `https://host` in the file.
const hosts = async (body, css) => {
  const files = { 'p.html': page(body) }
  if (css !== undefined) files['a.css'] = css
  return (await violations(files)).length
}

test('character references in attribute values are decoded before the check', async () => {
  assert.equal(await hosts('<div style="background:url(&quot;https://t.example/p.png&quot;)"></div>'), 1)
  assert.equal(await hosts('<img src="https&colon;//t.example/p.png">'), 1)
  assert.equal(await hosts('<img src="&#104;ttps://t.example/p.png">'), 1)
  assert.equal(await hosts('<img src="&#x2f;&#x2f;t.example/p.png">'), 1)
  assert.equal(await hosts('<img src="//t.example/p.png?a=1&amp;b=2">'), 1)
})

test('backslash, single-slash and whitespace forms of an external URL are reported', async () => {
  for (const src of ['\\\\t.example/p.png', '/\\t.example/p.png', 'https:/t.example/p.png', 'https:t.example/p.png', 'HTTPS://t.example/p.png', ' //t.example/p.png', 'ht\ntps://t.example/p.png', '/\t/t.example/p.png']) {
    assert.equal(await hosts(`<img src="${src}">`), 1, JSON.stringify(src))
  }
})

test('same-origin, fragment, data and relative references still pass', async () => {
  for (const src of ['/_next/static/a.png', 'a.png', '../a.png', '#x', '?q=1', 'data:image/png;base64,AAAA', '', '/a//b.png', '/a/https://x']) {
    assert.equal(await hosts(`<img src="${src}">`), 0, JSON.stringify(src))
  }
})

test('more loading attributes: imagesrcset, ping, background, meta refresh, srcdoc', async () => {
  assert.equal(await hosts('<link rel="preload" as="image" href="/a.png" imagesrcset="/a.png 1x, https://t.example/b.png 2x">'), 1)
  assert.equal(await hosts('<a href="/x" ping="https://t.example/beacon">x</a>'), 1)
  assert.equal(await hosts('<table background="//t.example/bg.png"></table>'), 1)
  assert.equal(await hosts('<meta http-equiv="refresh" content="0; url=https://t.example/">'), 1)
  assert.equal(await hosts('<meta http-equiv="Refresh" content="5;URL=\'//t.example/\'">'), 1)
  assert.equal(await hosts('<meta http-equiv="refresh" content="30">'), 0)
  assert.equal(await hosts('<iframe srcdoc="&lt;img src=&quot;https://t.example/p.png&quot;&gt;"></iframe>'), 1)
  assert.equal(await hosts('<iframe srcdoc="&lt;p&gt;hello&lt;/p&gt;"></iframe>'), 0)
})

test('CSS: image-set strings, escapes and unquoted forms are reported', async () => {
  assert.equal(await hosts('', 'a{background:image-set("https://t.example/a.png" 1x, "/b.png" 2x)}'), 1)
  assert.equal(await hosts('', 'a{background:-webkit-image-set("//t.example/a.png" 1x)}'), 1)
  assert.equal(await hosts('', 'a{background:url(\\68ttps://t.example/a.png)}'), 1)
  assert.equal(await hosts('', 'a{background:url("\\2f\\2ft.example/a.png")}'), 1)
  assert.equal(await hosts('', 'a{background:url(/\\/t.example/a.png)}'), 1)
  assert.equal(await hosts('', '@import url(https://t.example/a.css);'), 1)
  assert.equal(await hosts('', "a{background:image-set('/a.png' 1x, '/b.png' 2x);content:'https://not-a-load.example'}"), 0)
})

test('CSS is read in one pass: comments, strings and escapes cannot hide a later URL', async () => {
  // a comment opener inside a string is text, not a comment
  assert.equal(await hosts('', 'a{content:"/*"} b{background:url(https://t.example/a.png)} /* end */'), 1)
  assert.equal(await hosts('', "a{content:'/*'} b{background:url(//t.example/a.png)} c{content:'*/'}"), 1)
  // a comment hides what is inside it, and only that
  assert.equal(await hosts('', '/* url(https://t.example/a.png) */ a{background:url(/a.png)}'), 0)
  assert.equal(await hosts('', '/* x */ a{background:url(https://t.example/a.png)} /* y */'), 1)
  // an escaped quote does not end the string
  assert.equal(await hosts('', 'a{content:"\\"";background:url("https://t.example/a.png")}'), 1)
  assert.equal(await hosts('', 'a{content:"a\\\\";background:url(https://t.example/a.png)}'), 1)
  // escapes in the function or at-rule name
  assert.equal(await hosts('', 'a{background:\\75rl(https://t.example/a.png)}'), 1)
  assert.equal(await hosts('', 'a{background:u\\72 l("//t.example/a.png")}'), 1)
  assert.equal(await hosts('', '@\\69mport "https://t.example/a.css";'), 1)
  assert.equal(await hosts('', '@IMPORT\n"//t.example/a.css";'), 1)
  // nested functions inside image-set
  assert.equal(await hosts('', 'a{background:image-set("/a.avif" type("image/avif"), "https://t.example/b.png" type("image/png"))}'), 1)
  assert.equal(await hosts('', 'a{background:image-set(url(/a.png) 1x, url(https://t.example/b.png) 2x)}'), 1)
  assert.equal(await hosts('', 'a{background:image-set("/a.avif" type("image/avif"), "/b.png" type("image/png"))}'), 0)
  // unterminated constructs still report what precedes and do not throw
  assert.equal(await hosts('', 'a{background:url(https://t.example/a.png'), 1)
  assert.equal(await hosts('', 'a{background:url(https://t.example/a.png)} b{content:"unterminated'), 1)
  // the same reader handles style attributes and style elements
  assert.equal(await hosts('<p style="content:&quot;/*&quot;;background:url(//t.example/a.png)">x</p>'), 1)
  assert.equal(await hosts('<style>a{content:"/*"} b{background:url(https://t.example/a.png)}</style>'), 1)
})

test('CSS newline forms and url() recovery cannot hide a later URL', async () => {
  const ext = 'b{background:url(https://t.example/a.png)}'
  // form feed and lone CR are newlines: they end a bad string, and an escaped one continues it
  assert.equal(await hosts('', `a{content:"x\f} ${ext}`), 1)
  assert.equal(await hosts('', `a{content:"x\r} ${ext}`), 1)
  assert.equal(await hosts('', `a{content:"x\\\r\ny"} ${ext}`), 1)
  assert.equal(await hosts('', `a{content:"x\\\fy"} ${ext}`), 1)
  // CRLF after a hex escape is one whitespace, in a name and in a URL
  assert.equal(await hosts('', 'a{background:\\75\r\nrl(https://t.example/a.png)}'), 1)
  assert.equal(await hosts('', 'a{background:url(\\68\r\nttps://t.example/a.png)}'), 1)
  // after a quoted url() argument the rest is tokenized, not skipped raw
  assert.equal(await hosts('', `a{background:url("/a.png" ")")} ${ext}`), 1)
  assert.equal(await hosts('', `a{background:url("/a.png" /* ) */ )} ${ext}`), 1)
  assert.equal(await hosts('', 'a{background:url("/a.png")} /* url(https://t.example/a.png) */'), 0)
  // a bad unquoted url(): an escaped ) does not end the recovery early
  // (a bad url token runs to the next unescaped `)`, as in a browser: here that
  // is the one closing the later url(), so the browser never loads it either)
  assert.equal(await hosts('', `a{background:url(/a b\\) "} ${ext}`), 0)
  assert.equal(await hosts('', `a{background:url(/a b\\) ")} ${ext}`), 1)
  assert.equal(await hosts('', `a{background:url(/a b\\))} ${ext}`), 1)
})

test('CSS src() is an ordinary function whose string argument is a URL', async () => {
  const ext = 'b{background:url(https://t.example/a.png)}'
  assert.equal(await hosts('', 'a{background:src("https://t.example/a.png")}'), 1)
  assert.equal(await hosts('', 'a{background:src(/**/"https://t.example/a.png")}'), 1)
  assert.equal(await hosts('', `a{background:src(x ")")} ${ext}`), 1)
  assert.equal(await hosts('', 'a{background:src("/a.png")}'), 0)
})
