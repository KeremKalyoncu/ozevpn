// One DNS query for example.org and the same packet inside WireGuard. The bytes
// are real: lib.test.ts decrypts the second one and gets the first one back.
// Addresses other than the home network's are documentation addresses.
export const PLAIN =
  '450000393c1d4000401100a5c0a80114cb007135ca6c003500254a711a2b01000001000000000000076578616d706c65036f72670000010001';
export const SEALED =
  '4500007c3c1e400040111262c0a80114c6336401ca6c096800680112040000009ec0317d2900000000000000a1b37397d2427a8bb133bd3b01c2ea694075d7f2ae7c1833c7fa1123e6ccd868a36a33ebfcdf0a590c4be5491483caf34b6d8b89e660b07795ac3d42e1039b89a31bc8b6de981bbd65eeeaefb6f63204';

export const bytes = (hex: string): string[] => hex.match(/../g) ?? [];

/** The bytes of PLAIN that spell the site's name. */
export const inName = (index: number) => index >= 41 && index < 52;
