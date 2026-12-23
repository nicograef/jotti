interface MdastNode {
  type: string
  value?: string
  children?: MdastNode[]
}

// HTML-Kommentare im Markdown sind interne Notizen und gehören nicht in den
// öffentlichen Seitenquelltext.
export function remarkStripComments() {
  return function strip(node: MdastNode): void {
    if (!node.children) return
    node.children = node.children.filter(
      (child) =>
        child.type !== 'html' ||
        child.value?.replaceAll(/<!--[\s\S]*?-->/g, '').trim() !== '',
    )
    for (const child of node.children) strip(child)
  }
}
