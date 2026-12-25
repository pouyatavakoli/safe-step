import { defineMessages } from "@/lib/i18n";
import type { Section } from "./InfoPage";

type Page = { title: string; lead: string; sections: Section[] };
type InfoMessages = {
  links: string;
  help: Page & { emergency: string; emergencyLead: string; numbers: Record<"110" | "115" | "125" | "112" | "123", string> };
  rules: Page;
  privacy: Page;
  terms: Page;
};

export const infoMessages = defineMessages<InfoMessages>(
  {
    links: "More about SafeStep",
    help: {
      title: "Help",
      lead: "Quick answers, and numbers to call when you need help now.",
      emergency: "Emergency numbers in Iran",
      emergencyLead: "Tap a number to call it.",
      numbers: { "110": "Police", "115": "Ambulance", "125": "Fire", "112": "Red Crescent", "123": "Social emergency" },
      sections: [
        { title: "Why does a neighbourhood have no score?", text: "Too few people have rated it. We never guess, so the score appears when enough ratings are in." },
        { title: "Why is a tile locked?", text: "We open neighbourhoods one by one, once people who live there have checked them. You can see where it is, but not rate it or write about it yet." },
        { title: "How do I rate a place?", text: "Log in, choose a tile on the map and press “Rate it”. You can change or delete your rating at any time." },
        { title: "What is a safety note?", text: "A short description of what you saw, such as the light and the crowd. When enough people agree, it is marked as confirmed." },
        { title: "I did not get the email", text: "Look in your spam folder first. You can ask for a new link on your dashboard, or on the login page." },
        { title: "Somebody wrote something unkind or false", text: "Press “Report” under the post and choose a reason. An admin reads every report, and the writer never sees who sent it." },
        { title: "How do I become an admin?", text: "Helpful posts earn votes, and votes give you karma. With enough karma, your dashboard shows a form to apply." },
      ],
    },
    rules: {
      title: "Community rules",
      lead: "Be the neighbour you would like to have.",
      sections: [
        { title: "Please do", points: ["Write about what you saw yourself, and say when.", "Describe places: light, crowds, transport, steps, shops.", "Update or delete your post when things change."] },
        { title: "Please do not", points: ["Judge groups of people by where they come from, what they believe or how they look.", "Share somebody's name, address, car or face without their permission.", "Post adverts, or the same thing many times.", "Give advice that could put somebody in danger."] },
        { title: "When somebody breaks a rule", points: ["An admin can remove the post. The writer gets a notification.", "An admin can ban the writer from writing, voting and rating. The first ban is short, and each later one lasts twice as long. After several, it is for good.", "A banned person can still log in and read everything."] },
      ],
    },
    privacy: {
      title: "Privacy",
      lead: "What we keep about you, why, and how to remove it.",
      sections: [
        { title: "What everyone can see", points: ["Your display name, what you wrote about yourself, your karma and your posts.", "The day you joined."] },
        { title: "What only you can see", points: ["Your email address and your trust score.", "Your own ratings. Others see only averages.", "Which cities you know, and how."] },
        { title: "What admins can see", points: ["Reports, and who sent them.", "Bans and the reasons for them."] },
        { title: "Cookies", text: "We use one cookie to keep you logged in, one to remember your language and one to remember the city you looked at last. We use none for adverts." },
        { title: "On your device", text: "Maps you open stay on your device, so they work without internet. They hold public scores and posts, never your account, votes or ratings. Your recent searches stay there too, and go away when you log out. You can remove saved maps on the cities page." },
        { title: "Your location", text: "The site asks for your location only when you press the location button on the map. Your phone works out the neighbourhood itself, and your position is never sent to us or saved." },
        { title: "Photos", text: "Photos are links to other sites. When a photo loads, that site can see your internet address, as with any page you open." },
        { title: "Removing your data", text: "You can delete your account in your settings. Your name, email and ratings are deleted. Your posts stay, without your name, so that conversations still make sense. Delete posts first if you want them gone too." },
      ],
    },
    terms: {
      title: "Terms of use",
      lead: "The short version: use your own judgement, and be kind.",
      sections: [
        { title: "Scores are opinions", text: "Scores and notes come from people, not from the police or the city. They can be wrong or out of date. Do not use them as your only reason to go somewhere, or to stay away." },
        { title: "Your account", points: ["Use an email address that is yours, and keep your password to yourself.", "Have one account. Do not use several to vote."] },
        { title: "What you write", points: ["You are responsible for it, and it must follow the community rules.", "It stays yours. You allow SafeStep to show it on the site."] },
        { title: "Donations", points: ["Donations are gifts that pay for running the site.", "A cat stays on the map for the number of days you choose, and then leaves. Nothing renews by itself.", "Admins can rename or hide a cat whose name breaks the community rules."] },
        { title: "Map data", text: "The shapes of neighbourhoods come from OpenStreetMap contributors, under the Open Database Licence." },
      ],
    },
  },
  {
    fa: {
      links: "بیشتر دربارهٔ سیف‌استپ",
      help: {
        title: "راهنما",
        lead: "پاسخ‌های کوتاه، و شماره‌هایی برای وقتی که همین حالا کمک لازم دارید.",
        emergency: "شماره‌های اضطراری ایران",
        emergencyLead: "برای تماس، روی شماره بزنید.",
        numbers: { "110": "پلیس", "115": "اورژانس", "125": "آتش‌نشانی", "112": "هلال احمر", "123": "اورژانس اجتماعی" },
        sections: [
          { title: "چرا یک محله نمره ندارد؟", text: "هنوز افراد کمی به آن امتیاز داده‌اند. ما هرگز حدس نمی‌زنیم؛ وقتی امتیاز کافی برسد، نمره نمایش داده می‌شود." },
          { title: "چرا یک کاشی قفل است؟", text: "محله‌ها را یکی‌یکی باز می‌کنیم، وقتی اهالی آن‌ها را بررسی کرده باشند. جای آن را می‌بینید، اما هنوز نمی‌توانید امتیاز بدهید یا بنویسید." },
          { title: "چطور امتیاز بدهم؟", text: "وارد شوید، یک کاشی را روی نقشه انتخاب کنید و «امتیاز بدهید» را بزنید. هر زمان می‌توانید امتیازتان را تغییر دهید یا حذف کنید." },
          { title: "یادداشت امنیتی چیست؟", text: "توضیح کوتاهی از آنچه دیده‌اید، مانند نور و شلوغی. وقتی افراد کافی موافق باشند، تأییدشده علامت می‌خورد." },
          { title: "ایمیل به دستم نرسید", text: "ابتدا پوشهٔ هرزنامه را ببینید. می‌توانید در داشبورد یا صفحهٔ ورود پیوند تازه بخواهید." },
          { title: "کسی مطلب نامهربان یا نادرستی نوشته است", text: "زیر مطلب «گزارش» را بزنید و دلیل را انتخاب کنید. یک مدیر همهٔ گزارش‌ها را می‌خواند و نویسنده هرگز نمی‌بیند چه کسی گزارش داده است." },
          { title: "چطور مدیر شوم؟", text: "مطالب مفید رأی می‌گیرند و رأی‌ها کارما می‌دهند. با کارمای کافی، فرم درخواست در داشبورد شما نمایش داده می‌شود." },
        ],
      },
      rules: {
        title: "قوانین جامعه",
        lead: "همان همسایه‌ای باشید که دوست دارید داشته باشید.",
        sections: [
          { title: "لطفاً", points: ["دربارهٔ چیزی بنویسید که خودتان دیده‌اید، و بگویید چه زمانی.", "مکان‌ها را توصیف کنید: نور، شلوغی، رفت‌وآمد، پله‌ها، مغازه‌ها.", "وقتی اوضاع عوض شد، مطلبتان را ویرایش یا حذف کنید."] },
          { title: "لطفاً نه", points: ["دربارهٔ گروه‌های مردم به‌خاطر زادگاه، باور یا ظاهرشان قضاوت نکنید.", "نام، نشانی، خودرو یا چهرهٔ کسی را بدون اجازه منتشر نکنید.", "تبلیغ نگذارید و یک چیز را بارها ننویسید.", "توصیه‌ای نکنید که کسی را به خطر بیندازد."] },
          { title: "وقتی کسی قانونی را زیر پا بگذارد", points: ["مدیر می‌تواند مطلب را حذف کند. نویسنده اعلان می‌گیرد.", "مدیر می‌تواند نویسنده را از نوشتن، رأی و امتیاز دادن محروم کند. بار اول کوتاه است و هر بار بعدی دو برابر طول می‌کشد. پس از چند بار، همیشگی می‌شود.", "کسی که مسدود شده همچنان می‌تواند وارد شود و همه‌چیز را بخواند."] },
        ],
      },
      privacy: {
        title: "حریم خصوصی",
        lead: "چه چیزی از شما نگه می‌داریم، چرا، و چطور آن را پاک کنید.",
        sections: [
          { title: "آنچه همه می‌بینند", points: ["نام نمایشی، متن دربارهٔ شما، کارما و مطالبتان.", "روزی که عضو شده‌اید."] },
          { title: "آنچه فقط شما می‌بینید", points: ["نشانی ایمیل و میزان اعتماد شما.", "امتیازهایی که داده‌اید. دیگران فقط میانگین را می‌بینند.", "شهرهایی که می‌شناسید و چگونگی آن."] },
          { title: "آنچه مدیران می‌بینند", points: ["گزارش‌ها و فرستندهٔ آن‌ها.", "مسدودی‌ها و دلیلشان."] },
          { title: "کوکی‌ها", text: "یک کوکی برای وارد ماندن شما، یکی برای به خاطر سپردن زبان و یکی برای آخرین شهری که دیده‌اید داریم. برای تبلیغات هیچ کوکی نداریم." },
          { title: "روی دستگاه شما", text: "نقشه‌هایی که باز می‌کنید روی دستگاه شما می‌مانند تا بدون اینترنت هم کار کنند. در آن‌ها فقط امتیازها و مطالب عمومی است، نه حساب، رأی یا امتیاز شما. جست‌وجوهای اخیر شما هم همان‌جا می‌ماند و با خروج پاک می‌شود. نقشه‌های ذخیره‌شده را می‌توانید در صفحهٔ شهرها حذف کنید." },
          { title: "موقعیت شما", text: "سایت فقط وقتی دکمهٔ موقعیت روی نقشه را بزنید موقعیت شما را می‌پرسد. گوشی شما خودش محله را پیدا می‌کند، و جای شما نه برای ما فرستاده می‌شود و نه ذخیره." },
          { title: "عکس‌ها", text: "عکس‌ها پیوندی به سایت‌های دیگرند. هنگام نمایش عکس، آن سایت نشانی اینترنتی شما را می‌بیند، مانند هر صفحه‌ای که باز می‌کنید." },
          { title: "پاک کردن داده‌ها", text: "می‌توانید حساب خود را در تنظیمات حذف کنید. نام، ایمیل و امتیازهای شما پاک می‌شود. مطالبتان بدون نام شما می‌ماند تا گفت‌وگوها معنا داشته باشند. اگر می‌خواهید آن‌ها هم نباشند، ابتدا حذفشان کنید." },
        ],
      },
      terms: {
        title: "شرایط استفاده",
        lead: "خلاصه: به قضاوت خودتان تکیه کنید و مهربان باشید.",
        sections: [
          { title: "نمره‌ها نظر مردم‌اند", text: "نمره‌ها و یادداشت‌ها از مردم است، نه از پلیس یا شهرداری. ممکن است نادرست یا قدیمی باشند. آن‌ها را تنها دلیل رفتن یا نرفتن به جایی نکنید." },
          { title: "حساب شما", points: ["از ایمیل خودتان استفاده کنید و رمز عبور را به کسی ندهید.", "یک حساب داشته باشید. با چند حساب رأی ندهید."] },
          { title: "آنچه می‌نویسید", points: ["مسئولیت آن با شماست و باید از قوانین جامعه پیروی کند.", "مال شما می‌ماند. به سیف‌استپ اجازه می‌دهید آن را در سایت نشان دهد."] },
          { title: "کمک‌های مالی", points: ["کمک‌ها هدیه‌اند و هزینهٔ ادارهٔ سایت را می‌پردازند.", "گربه به تعداد روزی که انتخاب می‌کنید روی نقشه می‌ماند و بعد می‌رود. چیزی خودبه‌خود تمدید نمی‌شود.", "مدیران می‌توانند گربه‌ای را که نامش خلاف قوانین است تغییر نام دهند یا پنهان کنند."] },
          { title: "دادهٔ نقشه", text: "شکل محله‌ها از مشارکت‌کنندگان OpenStreetMap و با مجوز Open Database Licence است." },
        ],
      },
    },
  },
);
