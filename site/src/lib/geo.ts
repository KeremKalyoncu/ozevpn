export type Place = readonly [lat: number, lng: number];

const rad = (deg: number) => (deg * Math.PI) / 180;

/** Great-circle distance in kilometres. */
export function distanceKm(a: Place, b: Place): number {
  const h =
    Math.sin(rad(b[0] - a[0]) / 2) ** 2 +
    Math.cos(rad(a[0])) * Math.cos(rad(b[0])) * Math.sin(rad(b[1] - a[1]) / 2) ** 2;
  return 2 * 6371 * Math.asin(Math.sqrt(h));
}

/** Lowest possible round trip in ms: light covers about 200 km of fibre per ms. */
export const fibreFloorMs = (km: number) => (2 * km) / 200;

/** Globe angles that bring a place to the front. */
export const facing = ([lat, lng]: Place) => ({ phi: 1.5 * Math.PI - rad(lng), theta: rad(lat) * 0.6 });

/** The equivalent of `target` that is the shortest turn away from `from`. */
export function nearestTurn(from: number, target: number): number {
  const full = 2 * Math.PI;
  return target + Math.round((from - target) / full) * full;
}

/** Where cobe draws a place, in globe radii from the centre (y up). It is on the near side when z > 0. */
export function project([lat, lng]: Place, phi: number, theta: number) {
  const x = Math.cos(rad(lat)) * Math.cos(rad(lng));
  const y = Math.sin(rad(lat));
  const z = -Math.cos(rad(lat)) * Math.sin(rad(lng));
  const depth = Math.cos(phi) * z - Math.sin(phi) * x;
  return {
    x: Math.cos(phi) * x + Math.sin(phi) * z,
    y: Math.cos(theta) * y - Math.sin(theta) * depth,
    z: Math.sin(theta) * y + Math.cos(theta) * depth,
  };
}
