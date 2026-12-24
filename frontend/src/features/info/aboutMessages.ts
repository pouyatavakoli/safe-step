import { defineMessages } from "@/lib/i18n";

type Section = { title: string; points: string[] };
type AboutMessages = { title: string; lead: string; sections: Section[]; caution: string; mapTitle: string; map: string; notFound: string; notFoundLead: string; failed: string; failedLead: string; home: string };

export const aboutMessages = defineMessages<AboutMessages>(
  {
    title: "About SafeStep",
    lead: "SafeStep helps visitors understand a neighbourhood before they go. Everything here comes from people who have been there.",
    sections: [
      {
        title: "How scores work",
        points: [
          "People rate a neighbourhood for daytime safety, night safety, theft and how comfortable it is to be there alone.",
          "Newer ratings count for more than old ones. So do ratings from people who know the place well, or whom others trust.",
          "A neighbourhood shows no score until enough people have rated it. We never guess.",
          "More dots under a score mean more ratings.",
        ],
      },
      {
        title: "Safety notes",
        points: [
          "A safety note describes what somebody saw, such as light and crowds.",
          "A note is confirmed when enough people agree with it. If you noticed the same thing, vote it up.",
        ],
      },
      {
        title: "Community rules",
        points: [
          "Write about what you saw yourself.",
          "Describe places, not groups of people.",
          "Never share somebody's name, address or face without their permission.",
          "Report posts that are unkind, false or dangerous. An admin will read your report.",
          "People who break the rules can be banned from writing for some time.",
        ],
      },
    ],
    caution: "Scores are opinions, not a guarantee. In an emergency in Iran, call the police on 110 or an ambulance on 115.",
    mapTitle: "The map",
    map: "The shapes of the neighbourhoods come from OpenStreetMap and its contributors, under the Open Database Licence.",
    notFound: "This page wandered off",
    notFoundLead: "The address may be old, or have a typing mistake.",
    failed: "Something went wrong",
    failedLead: "It is not your fault. Try again, or go back to the map.",
    home: "Go to the map",
  },
  {
    fa: {
      title: "دربارهٔ سیف‌استپ",
      lead: "سیف‌استپ کمک می‌کند پیش از رفتن به یک محله، آن را بشناسید. همه‌چیز اینجا از کسانی است که آنجا بوده‌اند.",
      sections: [
        {
          title: "امتیازها چطور حساب می‌شوند",
          points: [
            "مردم به امنیت روز، امنیت شب، سرقت و راحتی تنها بودن در هر محله امتیاز می‌دهند.",
            "امتیازهای تازه وزن بیشتری دارند. امتیاز کسانی که محله را خوب می‌شناسند یا دیگران به آن‌ها اعتماد دارند هم همین‌طور.",
            "تا وقتی افراد کافی امتیاز نداده‌اند، امتیازی نشان نمی‌دهیم. هرگز حدس نمی‌زنیم.",
            "نقطه‌های بیشتر زیر امتیاز یعنی افراد بیشتری امتیاز داده‌اند.",
          ],
        },
        {
          title: "یادداشت‌های امنیتی",
          points: [
            "یادداشت امنیتی می‌گوید کسی چه دیده است، مانند نور و شلوغی.",
            "وقتی افراد کافی با یادداشتی موافق باشند، تأیید می‌شود. اگر شما هم همان را دیده‌اید، رأی مثبت بدهید.",
          ],
        },
        {
          title: "قوانین جامعه",
          points: [
            "دربارهٔ چیزی بنویسید که خودتان دیده‌اید.",
            "مکان‌ها را توصیف کنید، نه گروه‌های مردم را.",
            "نام، نشانی یا چهرهٔ کسی را بدون اجازه منتشر نکنید.",
            "مطالب نامهربان، نادرست یا خطرناک را گزارش کنید. یک مدیر گزارش شما را می‌خواند.",
            "کسانی که قوانین را زیر پا بگذارند ممکن است برای مدتی از نوشتن محروم شوند.",
          ],
        },
      ],
      caution: "امتیازها نظر مردم‌اند و تضمین نیستند. در ایران، در شرایط اضطراری با پلیس ۱۱۰ یا اورژانس ۱۱۵ تماس بگیرید.",
      mapTitle: "نقشه",
      map: "شکل محله‌ها از OpenStreetMap و مشارکت‌کنندگان آن، با مجوز Open Database Licence گرفته شده است.",
      notFound: "این صفحه راهش را گم کرده است",
      notFoundLead: "شاید نشانی قدیمی باشد یا اشتباه نوشته شده باشد.",
      failed: "مشکلی پیش آمد",
      failedLead: "تقصیر شما نیست. دوباره تلاش کنید یا به نقشه برگردید.",
      home: "رفتن به نقشه",
    },
  },
);
