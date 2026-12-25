import { makeCity, type Place } from "@/features/map/city";
import data from "./tehran.json";
import { tehranLandmarks } from "./tehranLandmarks";

/** From OpenStreetMap (ODbL). Every map must show the credit. See docs/FRONTEND.md. */
export default makeCity({
  slug: "tehran",
  places: (data as unknown as { neighborhoods: Place[] }).neighborhoods,
  landmarks: tehranLandmarks,
  ridge: { name: "alborz", from: 330, to: 1290, height: 1, side: "north" },
  mascot: { home: "saadat-abad", says: { en: "Meow", fa: "میو" } },
  taxi: "vanak",
});
