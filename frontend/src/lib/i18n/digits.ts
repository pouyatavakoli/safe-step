/** Reads a whole number typed with Latin, Persian or Arabic digits, with or without separators. Null when it is not one. */
export function wholeNumber(text: string): number | null {
  const plain = text
    .replace(/[۰-۹]/g, (digit) => String(digit.charCodeAt(0) - 0x06f0))
    .replace(/[٠-٩]/g, (digit) => String(digit.charCodeAt(0) - 0x0660))
    .replace(/[\s,٬،]/g, "");
  return /^\d{1,15}$/.test(plain) ? Number(plain) : null;
}
