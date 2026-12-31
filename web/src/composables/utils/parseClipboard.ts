// utils/parseClipboard.ts

/**
 * 解析剪贴板文本，按常见分隔符拆分成数组
 * @param text 剪贴板原始文本
 * @returns 拆分后的字符串数组（已 trim、已过滤空值）
 */
export function parseClipboardList(text: string): string[] {
  if (!text) return []

  return text
    .split(/[\s,，、;；\n\r\t]+/)
    .map(item => item.trim())
    .filter(item => item.length > 0)
}

/**
 * 判断文本中是否包含常见分隔符（用于区分"批量粘贴"和"单个粘贴"）
 */
export function hasListDelimiter(text: string): boolean {
  return /[\s,，、;；\n\r\t]/.test(text)
}