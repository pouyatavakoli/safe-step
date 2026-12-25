import { makeCity, type Place } from "@/features/map/city";
import data from "./hamedan.json";
import { hamedanLandmarks } from "./hamedanLandmarks";

/** From OpenStreetMap (ODbL). Every map must show the credit. See docs/FRONTEND.md. */
export default makeCity({
  slug: "hamedan",
  places: (data as unknown as { neighborhoods: Place[] }).neighborhoods,
  landmarks: hamedanLandmarks,
  ridge: { name: "alvand", from: 60, to: 800, height: 0.75, side: "south", rock: true },
  mascot: { home: "pardis", says: { en: "Mrrow", fa: "میاو" } },
  taxi: "bu-ali-tomb",
});
