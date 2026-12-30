export function toGb(bytes: number | undefined ) : string {
  if (!bytes || isNaN(bytes)) return '0';
  return (bytes / 1024 / 1024 / 1024).toPrecision(3);
}
