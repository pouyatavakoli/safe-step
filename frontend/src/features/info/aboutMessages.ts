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
          "People write reviews. A review can give 1 to 5 stars to the things somebody knows about, such as night safety, phone safety or street lighting. 5 is always best.",
          "Votes give a review weight. Votes up make its stars count for more, and votes down make them count for less.",
          "Newer reviews count for more than old ones. So do reviews from people whom others trust.",
          "A score with only a few reviews is grey and stands under “Not rated enough yet”. We never guess.",
          "More dots under a score mean that more reviews and votes stand behind it.",
        ],
      },
      {
        title: "Reviews",
        points: [
          "A review can have stars, a text and pictures. One of them is enough.",
          "You can review the same place as often as you like, for example by day and again by night.",
          "If you noticed the same thing as somebody else, vote their review up.",
        ],
      },
      {
        title: "Community rules",
        points: [
          "Write about what you saw yourself.",
          "Describe places, not groups of people.",
          "Never share somebody's name, address or face without their permission, in words or in pictures.",
          "Report reviews that are unkind, false or dangerous. An admin will read your report.",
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
          title: "نمره‌ها چطور حساب می‌شوند",
          points: [
            "مردم نقد می‌نویسند. هر نقد می‌تواند به چیزهایی که نویسنده می‌شناسد، مانند امنیت در شب، امنیت تلفن همراه یا روشنایی خیابان، ۱ تا ۵ ستاره بدهد. ۵ همیشه بهترین است.",
            "رأی‌ها به نقد وزن می‌دهند. رأی مثبت وزن ستاره‌هایش را بیشتر می‌کند و رأی منفی کمتر.",
            "نقدهای تازه وزن بیشتری دارند. نقدهای کسانی که دیگران به آن‌ها اعتماد دارند هم همین‌طور.",
            "نمره‌ای که نقدهای کمی دارد خاکستری است و زیر «هنوز امتیاز کافی ندارد» می‌آید. هرگز حدس نمی‌زنیم.",
            "نقطه‌های بیشتر زیر نمره یعنی نقدها و رأی‌های بیشتری پشت آن است.",
          ],
        },
        {
          title: "نقدها",
          points: [
            "نقد می‌تواند ستاره، متن و عکس داشته باشد. یکی از این‌ها هم کافی است.",
            "هر چند بار که بخواهید می‌توانید دربارهٔ یک جا نقد بنویسید، مثلاً یک بار برای روز و یک بار برای شب.",
            "اگر شما هم همان چیزی را دیده‌اید که دیگری نوشته، به نقدش رأی مثبت بدهید.",
          ],
        },
        {
          title: "قوانین جامعه",
          points: [
            "دربارهٔ چیزی بنویسید که خودتان دیده‌اید.",
            "مکان‌ها را توصیف کنید، نه گروه‌های مردم را.",
            "نام، نشانی یا چهرهٔ کسی را بدون اجازه منتشر نکنید، نه در متن و نه در عکس.",
            "نقدهای نامهربان، نادرست یا خطرناک را گزارش کنید. یک مدیر گزارش شما را می‌خواند.",
            "کسانی که قوانین را زیر پا بگذارند ممکن است برای مدتی از نوشتن محروم شوند.",
          ],
        },
      ],
      caution: "نمره‌ها نظر مردم‌اند و تضمین نیستند. در ایران، در شرایط اضطراری با پلیس ۱۱۰ یا اورژانس ۱۱۵ تماس بگیرید.",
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
