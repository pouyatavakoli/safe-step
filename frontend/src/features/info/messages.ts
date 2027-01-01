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
        { title: "Why is a score grey, or missing?", text: "A grey score has too few reviews to rely on, so it stands under “Not rated enough yet”. Without any stars there is no score at all. We never guess." },
        { title: "Why is a tile locked?", text: "We open neighbourhoods one by one, once people who live there have checked them. You can see where it is, but not review it yet." },
        { title: "How do I review a place?", text: "Log in, choose a tile on the map and press “Write a review”. Give stars to the things you know about, write a text, or add up to five pictures. One of these is enough, and you can leave out the rest." },
        { title: "Can I review the same place again?", text: "Yes, as often as you like. Write a new review when you were there at another time or when things have changed. You can change or delete each of your reviews at any time." },
        { title: "What do votes do?", text: "They give a review weight. The stars of a review with many votes up count for more in the score, and those of a review with votes down count for less." },
        { title: "Where did my older ratings and safety notes go?", text: "They are reviews now. Ratings never showed who gave them, so they became reviews without a name. Only you can see which ones are yours." },
        { title: "I did not get the email", text: "Look in your spam folder first. You can ask for a new link on your dashboard, or on the login page." },
        { title: "Somebody wrote something unkind or false", text: "Press “Report” under the review and choose a reason. An admin reads every report, and the writer never sees who sent it." },
        { title: "How do I become an admin?", text: "Helpful reviews earn votes, and votes give you karma. With enough karma, your dashboard shows a form to apply." },
      ],
    },
    rules: {
      title: "Community rules",
      lead: "Be the neighbour you would like to have.",
      sections: [
        { title: "Please do", points: ["Write about what you saw yourself, and say when.", "Describe places: light, crowds, transport, steps, shops.", "Write a new review when things change, or update the old one."] },
        { title: "Please do not", points: ["Judge groups of people by where they come from, what they believe or how they look.", "Share somebody's name, address, car or face without their permission, in words or in pictures.", "Post adverts, or the same review many times.", "Give advice that could put somebody in danger."] },
        { title: "When somebody breaks a rule", points: ["An admin can remove the review. The writer gets a notification.", "An admin can ban the writer from writing and voting. The first ban is short, and each later one lasts twice as long. After several, it is for good.", "A banned person can still log in and read everything."] },
      ],
    },
    privacy: {
      title: "Privacy",
      lead: "What we keep about you, why, and how to remove it.",
      sections: [
        { title: "What everyone can see", points: ["Your display name, what you wrote about yourself and your karma.", "Your reviews and replies, with their stars, texts and pictures.", "The day you joined."] },
        { title: "What only you can see", points: ["Your email address and your trust score.", "Which reviews without a name are yours. We made them from older ratings, and not even admins see whose they are.", "Which cities you know, and how."] },
        { title: "What admins can see", points: ["Reports, and who sent them.", "Bans and the reasons for them."] },
        { title: "Cookies", text: "We use one cookie to keep you logged in, one to remember your language and one to remember the city you looked at last. We use none for adverts." },
        { title: "On your device", text: "Maps you open stay on your device, so they work without internet. They hold public scores and reviews, never your account or votes. Your recent searches stay there too, and go away when you log out. You can remove saved maps on the cities page." },
        { title: "Your location", text: "The site asks for your location only when you press the location button on the map. Your phone works out the neighbourhood itself, and your position is never sent to us or saved." },
        { title: "Pictures", points: ["We store the pictures you add to a review. First we remove what the camera hid in the file, such as the place and time of the picture.", "Everyone can see a picture once its review is published. Deleting the review deletes its pictures too.", "Pictures in some older reviews are links to other sites. When one loads, that site can see your internet address, as with any page you open."] },
        { title: "Removing your data", text: "You can delete your account in your settings. Your name and email are deleted, and so are your reviews that never showed your name. Your other reviews stay, without your name, so that conversations still make sense. Delete those first if you want them gone too." },
      ],
    },
    terms: {
      title: "Terms of use",
      lead: "The short version: use your own judgement, and be kind.",
      sections: [
        { title: "Scores are opinions", text: "Scores and reviews come from people, not from the police or the city. They can be wrong or out of date. Do not use them as your only reason to go somewhere, or to stay away." },
        { title: "Your account", points: ["Use an email address that is yours, and keep your password to yourself.", "Have one account. Do not use several to vote."] },
        { title: "What you write", points: ["You are responsible for your texts and pictures, and they must follow the community rules.", "They stay yours. You allow SafeStep to show them on the site. Only add pictures that you may share."] },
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
          { title: "چرا نمره‌ای خاکستری است یا نیست؟", text: "نمرهٔ خاکستری نقدهای کمی دارد و هنوز نمی‌توان به آن تکیه کرد، پس زیر «هنوز امتیاز کافی ندارد» می‌آید. اگر کسی ستاره نداده باشد، نمره‌ای نیست. ما هرگز حدس نمی‌زنیم." },
          { title: "چرا یک کاشی قفل است؟", text: "محله‌ها را یکی‌یکی باز می‌کنیم، وقتی اهالی آن‌ها را بررسی کرده باشند. جای آن را می‌بینید، اما هنوز نمی‌توانید دربارهٔ آن نقد بنویسید." },
          { title: "چطور دربارهٔ جایی نقد بنویسم؟", text: "وارد شوید، یک کاشی را روی نقشه انتخاب کنید و «نوشتن نقد» را بزنید. به چیزهایی که می‌شناسید ستاره بدهید، متنی بنویسید یا تا پنج عکس بگذارید. یکی از این‌ها کافی است و بقیه لازم نیست." },
          { title: "می‌توانم دوباره دربارهٔ همان جا نقد بنویسم؟", text: "بله، هر چند بار که بخواهید. وقتی زمان دیگری آنجا بودید یا چیزی عوض شد، نقد تازه‌ای بنویسید. هر زمان می‌توانید هر یک از نقدهایتان را تغییر دهید یا حذف کنید." },
          { title: "رأی‌ها چه کار می‌کنند؟", text: "به نقد وزن می‌دهند. ستاره‌های نقدی که رأی مثبت زیادی دارد در نمره بیشتر حساب می‌شود و ستاره‌های نقدی با رأی منفی کمتر." },
          { title: "امتیازها و یادداشت‌های امنیتی قدیمی من کجا رفتند؟", text: "حالا نقد هستند. امتیازها هرگز نشان نمی‌دادند چه کسی آن‌ها را داده است، پس به نقدهای بی‌نام تبدیل شدند. فقط خودتان می‌بینید کدام‌ها مال شماست." },
          { title: "ایمیل به دستم نرسید", text: "ابتدا پوشهٔ هرزنامه را ببینید. می‌توانید در داشبورد یا صفحهٔ ورود پیوند تازه بخواهید." },
          { title: "کسی نقد نامهربان یا نادرستی نوشته است", text: "زیر نقد «گزارش» را بزنید و دلیل را انتخاب کنید. یک مدیر همهٔ گزارش‌ها را می‌خواند و نویسنده هرگز نمی‌بیند چه کسی گزارش داده است." },
          { title: "چطور مدیر شوم؟", text: "نقدهای مفید رأی می‌گیرند و رأی‌ها کارما می‌دهند. با کارمای کافی، فرم درخواست در داشبورد شما نمایش داده می‌شود." },
        ],
      },
      rules: {
        title: "قوانین جامعه",
        lead: "همان همسایه‌ای باشید که دوست دارید داشته باشید.",
        sections: [
          { title: "لطفاً", points: ["دربارهٔ چیزی بنویسید که خودتان دیده‌اید، و بگویید چه زمانی.", "مکان‌ها را توصیف کنید: نور، شلوغی، رفت‌وآمد، پله‌ها، مغازه‌ها.", "وقتی اوضاع عوض شد، نقد تازه‌ای بنویسید یا نقد قبلی را ویرایش کنید."] },
          { title: "لطفاً نه", points: ["دربارهٔ گروه‌های مردم به‌خاطر زادگاه، باور یا ظاهرشان قضاوت نکنید.", "نام، نشانی، خودرو یا چهرهٔ کسی را بدون اجازه منتشر نکنید، نه در متن و نه در عکس.", "تبلیغ نگذارید و یک نقد را بارها ننویسید.", "توصیه‌ای نکنید که کسی را به خطر بیندازد."] },
          { title: "وقتی کسی قانونی را زیر پا بگذارد", points: ["مدیر می‌تواند نقد را حذف کند. نویسنده اعلان می‌گیرد.", "مدیر می‌تواند نویسنده را از نوشتن و رأی دادن محروم کند. بار اول کوتاه است و هر بار بعدی دو برابر طول می‌کشد. پس از چند بار، همیشگی می‌شود.", "کسی که مسدود شده همچنان می‌تواند وارد شود و همه‌چیز را بخواند."] },
        ],
      },
      privacy: {
        title: "حریم خصوصی",
        lead: "چه چیزی از شما نگه می‌داریم، چرا، و چطور آن را پاک کنید.",
        sections: [
          { title: "آنچه همه می‌بینند", points: ["نام نمایشی، متن دربارهٔ شما و کارمایتان.", "نقدها و پاسخ‌هایتان، با ستاره‌ها، متن‌ها و عکس‌هایشان.", "روزی که عضو شده‌اید."] },
          { title: "آنچه فقط شما می‌بینید", points: ["نشانی ایمیل و میزان اعتماد شما.", "اینکه کدام نقدهای بی‌نام مال شماست. آن‌ها را از امتیازهای قدیمی ساخته‌ایم و حتی مدیران هم نمی‌بینند مال چه کسی است.", "شهرهایی که می‌شناسید و چگونگی آن."] },
          { title: "آنچه مدیران می‌بینند", points: ["گزارش‌ها و فرستندهٔ آن‌ها.", "مسدودی‌ها و دلیلشان."] },
          { title: "کوکی‌ها", text: "یک کوکی برای وارد ماندن شما، یکی برای به خاطر سپردن زبان و یکی برای آخرین شهری که دیده‌اید داریم. برای تبلیغات هیچ کوکی نداریم." },
          { title: "روی دستگاه شما", text: "نقشه‌هایی که باز می‌کنید روی دستگاه شما می‌مانند تا بدون اینترنت هم کار کنند. در آن‌ها فقط نمره‌ها و نقدهای عمومی است، نه حساب یا رأی شما. جست‌وجوهای اخیر شما هم همان‌جا می‌ماند و با خروج پاک می‌شود. نقشه‌های ذخیره‌شده را می‌توانید در صفحهٔ شهرها حذف کنید." },
          { title: "موقعیت شما", text: "سایت فقط وقتی دکمهٔ موقعیت روی نقشه را بزنید موقعیت شما را می‌پرسد. گوشی شما خودش محله را پیدا می‌کند، و جای شما نه برای ما فرستاده می‌شود و نه ذخیره." },
          { title: "عکس‌ها", points: ["عکس‌هایی را که به نقد اضافه می‌کنید نگه می‌داریم. پیش از آن، چیزهایی را که دوربین در فایل پنهان کرده است، مانند جا و زمان عکس، پاک می‌کنیم.", "وقتی نقد منتشر شود همه عکسش را می‌بینند. با حذف نقد، عکس‌هایش هم حذف می‌شود.", "عکس‌های بعضی از نقدهای قدیمی پیوندی به سایت‌های دیگرند. هنگام نمایش آن‌ها، آن سایت نشانی اینترنتی شما را می‌بیند، مانند هر صفحه‌ای که باز می‌کنید."] },
          { title: "پاک کردن داده‌ها", text: "می‌توانید حساب خود را در تنظیمات حذف کنید. نام و ایمیل شما و نقدهایی که هرگز نامتان را نشان نمی‌دادند پاک می‌شود. نقدهای دیگرتان بدون نام شما می‌ماند تا گفت‌وگوها معنا داشته باشند. اگر می‌خواهید آن‌ها هم نباشند، ابتدا حذفشان کنید." },
        ],
      },
      terms: {
        title: "شرایط استفاده",
        lead: "خلاصه: به قضاوت خودتان تکیه کنید و مهربان باشید.",
        sections: [
          { title: "نمره‌ها نظر مردم‌اند", text: "نمره‌ها و نقدها از مردم است، نه از پلیس یا شهرداری. ممکن است نادرست یا قدیمی باشند. آن‌ها را تنها دلیل رفتن یا نرفتن به جایی نکنید." },
          { title: "حساب شما", points: ["از ایمیل خودتان استفاده کنید و رمز عبور را به کسی ندهید.", "یک حساب داشته باشید. با چند حساب رأی ندهید."] },
          { title: "آنچه می‌نویسید", points: ["مسئولیت متن‌ها و عکس‌هایتان با شماست و باید از قوانین جامعه پیروی کنند.", "مال شما می‌مانند. به سیف‌استپ اجازه می‌دهید آن‌ها را در سایت نشان دهد. فقط عکس‌هایی بگذارید که اجازهٔ انتشارشان را دارید."] },
          { title: "کمک‌های مالی", points: ["کمک‌ها هدیه‌اند و هزینهٔ ادارهٔ سایت را می‌پردازند.", "گربه به تعداد روزی که انتخاب می‌کنید روی نقشه می‌ماند و بعد می‌رود. چیزی خودبه‌خود تمدید نمی‌شود.", "مدیران می‌توانند گربه‌ای را که نامش خلاف قوانین است تغییر نام دهند یا پنهان کنند."] },
          { title: "دادهٔ نقشه", text: "شکل محله‌ها از مشارکت‌کنندگان OpenStreetMap و با مجوز Open Database Licence است." },
        ],
      },
    },
  },
);
