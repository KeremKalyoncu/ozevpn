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
