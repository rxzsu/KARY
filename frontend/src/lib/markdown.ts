function escapeHTML(value: string): string {
  return value
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
    .replaceAll("'", '&#39;')
}

function renderInline(source: string): string {
  const code: string[] = []
  const links: string[] = []
  let html = escapeHTML(source).replace(/`([^`\n]+)`/g, (_match, value: string) => {
    const token = `KARYCODE${code.length}TOKEN`
    code.push(`<code>${value}</code>`)
    return token
  })

  html = html.replace(/\[([^\]]+)\]\((https?:\/\/[^\s)]+)\)/gi, (_match, label: string, url: string) => {
    const token = `KARYLINK${links.length}TOKEN`
    links.push(`<a href="${url}" target="_blank" rel="noopener noreferrer" data-changelog-link>${label}</a>`)
    return token
  })
  html = html.replace(/https?:\/\/[^\s<]+/gi, (raw) => {
    const url = raw.replace(/[.,!?;:]+$/, '')
    const trailing = raw.slice(url.length)
    if (!url) return raw
    return `<a href="${url}" target="_blank" rel="noopener noreferrer" data-changelog-link>${url}</a>${trailing}`
  })
  html = html.replace(/\*\*(.+?)\*\*|__(.+?)__/g, (_match, a: string, b: string) => `<strong>${a ?? b}</strong>`)
  html = html.replace(/~~(.+?)~~/g, '<del>$1</del>')
  html = html.replace(/(^|[^*])\*([^*\n]+)\*/g, '$1<em>$2</em>')

  code.forEach((value, index) => {
    html = html.replace(`KARYCODE${index}TOKEN`, value)
  })
  links.forEach((value, index) => {
    html = html.replace(`KARYLINK${index}TOKEN`, value)
  })
  return html
}

/** Render the safe, commonly used Markdown subset found in release notes. */
export function renderMarkdown(markdown: string): string {
  const output: string[] = []
  const paragraph: string[] = []
  let list: 'ul' | 'ol' | null = null
  let codeBlock: string[] | null = null

  const flushParagraph = () => {
    if (paragraph.length) output.push(`<p>${paragraph.map(renderInline).join('<br>')}</p>`)
    paragraph.length = 0
  }
  const closeList = () => {
    if (list) output.push(`</${list}>`)
    list = null
  }

  for (const line of markdown.replaceAll('\r', '').split('\n')) {
    if (codeBlock) {
      if (/^\s*```/.test(line)) {
        output.push(`<pre><code>${codeBlock.map(escapeHTML).join('\n')}</code></pre>`)
        codeBlock = null
      } else {
        codeBlock.push(line)
      }
      continue
    }

    const fence = line.match(/^\s*```/)
    if (fence) {
      flushParagraph()
      closeList()
      codeBlock = []
      continue
    }

    const heading = line.match(/^\s{0,3}(#{1,6})\s+(.+?)\s*#*\s*$/)
    if (heading) {
      flushParagraph()
      closeList()
      const level = Math.min(heading[1].length + 1, 4)
      output.push(`<h${level}>${renderInline(heading[2])}</h${level}>`)
      continue
    }

    const bullet = line.match(/^\s*[-+*]\s+(.+)$/)
    const numbered = line.match(/^\s*\d+[.)]\s+(.+)$/)
    if (bullet || numbered) {
      flushParagraph()
      const nextList = bullet ? 'ul' : 'ol'
      if (list !== nextList) {
        closeList()
        list = nextList
        output.push(`<${list}>`)
      }
      output.push(`<li>${renderInline((bullet ?? numbered)![1])}</li>`)
      continue
    }

    if (/^\s*(---+|___+|\*\*\*+)\s*$/.test(line)) {
      flushParagraph()
      closeList()
      output.push('<hr>')
      continue
    }

    if (!line.trim()) {
      flushParagraph()
      closeList()
      continue
    }

    closeList()
    paragraph.push(line.trim())
  }

  if (codeBlock) output.push(`<pre><code>${codeBlock.map(escapeHTML).join('\n')}</code></pre>`)
  flushParagraph()
  closeList()
  return output.join('')
}
