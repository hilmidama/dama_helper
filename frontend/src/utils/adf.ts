// Convert Atlassian Document Format (ADF) JSON to plain text

type AdfNode = {
  type?: string
  text?: string
  content?: AdfNode[]
}

export function adfToText(node: unknown): string {
  if (!node || typeof node !== 'object') return ''
  const n = node as AdfNode
  let text = ''

  if (typeof n.text === 'string') {
    text += n.text
  }

  if (Array.isArray(n.content)) {
    for (const child of n.content) {
      text += adfToText(child)
      const childType = (child as AdfNode).type
      if (
        childType === 'paragraph' ||
        childType === 'heading' ||
        childType === 'listItem' ||
        childType === 'blockquote' ||
        childType === 'rule'
      ) {
        text += '\n'
      }
    }
  }

  return text
}
