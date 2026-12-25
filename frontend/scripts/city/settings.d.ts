/** What scripts/city/<city>.mjs exports by default. build.mjs reads it. */
type Settings = {
  /** The part of the world to look at: west, south, east, north. */
  box: [west: number, south: number, east: number, north: number];
  /** How wide the board is, in units. Choose it so that the middle tile has about 1200 square units, as in Tehran. */
  width: number;
  /** Bends smaller than this many metres disappear. */
  detail: number;
  /** Better names, by the number of the OpenStreetMap relation. Names must be unique inside a city. */
  names: Record<number, [en: string, fa: string]>;
  /** Latin names for Persian names that have none in OpenStreetMap. */
  latin?: Record<string, string>;
  /** Relations that are not neighbourhoods. */
  skip?: number[];
  /** Slugs of tiles in the old town, on a mountain, and over an ancient city. */
  old?: string[];
  hills?: string[];
  ruins?: string[];
  /** Slugs of tiles that need another colour than the script chooses. */
  land?: Record<string, "forest" | "meadow" | "wheat" | "brick" | "stone" | "sand">;
};
export default Settings;
