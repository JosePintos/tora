// newId makes a random UUID (version 4). Not with crypto.randomUUID, which
// browsers offer only on HTTPS and localhost: opening the development server
// from a phone is neither.
export function newId(): string {
  const bytes = crypto.getRandomValues(new Uint8Array(16))
  // The version and the variant, which mark it as a random UUID.
  bytes[6] = (bytes[6] & 0x0f) | 0x40
  bytes[8] = (bytes[8] & 0x3f) | 0x80
  const hex = Array.from(bytes, (byte) => byte.toString(16).padStart(2, '0')).join('')
  return hex.replace(/^(.{8})(.{4})(.{4})(.{4})(.{12})$/, '$1-$2-$3-$4-$5')
}
