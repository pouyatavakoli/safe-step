import { defineMessages } from "@/lib/i18n";

export type Time = "day" | "night";

export const mapMessages = defineMessages(
  {
    title: "Safety map of Tehran",
    board: "Map of Tehran",
    day: "Day",
    night: "Night",
    time: "Time of day",
    zoomIn: "Zoom in",
    zoomOut: "Zoom out",
    home: "Show the whole map",
    legend: { day: "Daytime safety, out of 5", night: "Night safety, out of 5" },
    dots: "More dots, more ratings",
    tile: (name: string, score: string) => `${name}, ${score} out of 5`,
    unrated: (name: string) => `${name}, not enough ratings yet`,
    locked: (name: string) => `${name} is not open yet`,
    cat: "Sleeping cat",
    meow: "Meow",
    closed: "Tehran is not open yet. Come back soon.",
  },
  {
    fa: {
      title: "نقشهٔ امنیت تهران",
      board: "نقشهٔ تهران",
      day: "روز",
      night: "شب",
      time: "زمان روز",
      zoomIn: "بزرگ‌نمایی",
      zoomOut: "کوچک‌نمایی",
      home: "نمایش کل نقشه",
      legend: { day: "امنیت در روز، از ۵", night: "امنیت در شب، از ۵" },
      dots: "نقطهٔ بیشتر، امتیازدهندهٔ بیشتر",
      tile: (name, score) => `${name}، ${score} از ۵`,
      unrated: (name) => `${name}، هنوز امتیاز کافی ندارد`,
      locked: (name) => `${name} هنوز باز نشده است`,
      cat: "گربهٔ خوابیده",
      meow: "میو",
      closed: "تهران هنوز باز نشده است. به‌زودی برگردید.",
    },
  },
);
