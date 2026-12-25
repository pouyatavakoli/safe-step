import { makeCity, type Place } from "@/features/map/city";
import data from "./shiraz.json";
import { shirazHorizon, shirazLandmarks } from "./shirazLandmarks";

/** From OpenStreetMap (ODbL). Every map must show the credit. See docs/FRONTEND.md. */
export default makeCity({
  slug: "shiraz",
  places: (data as unknown as { neighborhoods: Place[] }).neighborhoods,
  landmarks: shirazLandmarks,
  ridge: { name: "zagros", from: 560, to: 1440, height: 0.8, side: "north", rock: true },
  horizon: shirazHorizon,
  mascot: { home: "mahdi-abad", says: { en: "Purr", fa: "خُرخُر" } },
  taxi: "zand",
});
