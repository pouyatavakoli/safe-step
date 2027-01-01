import { defineMessages } from "@/lib/i18n";
import type { PermissionKey } from "@/lib/types";

type AdminMessages = {
  area: string; back: string; overview: string; noAccess: string; noAccessLead: string; noPermission: string; toMap: string;
  role: string; roles: Record<"user" | "admin" | "owner", string>; permissions: string; noPermissions: string; everywhere: string;
  permission: Record<PermissionKey, string>;
};

export const adminMessages = defineMessages<AdminMessages>(
  {
    area: "Admin",
    back: "Back to the site",
    overview: "Overview",
    noAccess: "This page is for admins",
    noAccessLead: "Your account does not have access. If you think it should, ask the owner.",
    noPermission: "You do not have permission for this page",
    toMap: "Go to the map",
    role: "Your role",
    roles: { user: "User", admin: "Admin", owner: "Owner" },
    permissions: "Your permissions",
    noPermissions: "You have no permissions yet. The owner can give you some.",
    everywhere: "Every city",
    permission: {
      "neighborhoods.manage": "Add, open and lock neighbourhoods",
      "content.moderate": "Remove and restore posts",
      "reports.review": "Review reports",
      "stats.view": "See statistics",
      "cities.manage": "Add, open and lock cities",
      "users.view": "See users",
      "users.ban": "Ban users",
      "safety.manage": "Change safety note choices",
      "donations.manage": "Manage cats and donations",
      "settings.manage": "Change score settings",
      "admins.manage": "Give and take back permissions",
    },
  },
  {
    fa: {
      area: "مدیریت",
      back: "بازگشت به سایت",
      overview: "نمای کلی",
      noAccess: "این صفحه برای مدیران است",
      noAccessLead: "حساب شما دسترسی ندارد. اگر فکر می‌کنید باید داشته باشد، از مالک سایت بپرسید.",
      noPermission: "برای این صفحه مجوز ندارید",
      toMap: "رفتن به نقشه",
      role: "نقش شما",
      roles: { user: "کاربر", admin: "مدیر", owner: "مالک" },
      permissions: "مجوزهای شما",
      noPermissions: "هنوز مجوزی ندارید. مالک سایت می‌تواند به شما مجوز بدهد.",
      everywhere: "همهٔ شهرها",
      permission: {
        "neighborhoods.manage": "افزودن، باز و قفل کردن محله‌ها",
        "content.moderate": "حذف و بازگرداندن مطالب",
        "reports.review": "بررسی گزارش‌ها",
        "stats.view": "دیدن آمار",
        "cities.manage": "افزودن، باز و قفل کردن شهرها",
        "users.view": "دیدن کاربران",
        "users.ban": "مسدود کردن کاربران",
        "safety.manage": "تغییر گزینه‌های یادداشت امنیتی",
        "donations.manage": "مدیریت گربه‌ها و کمک‌ها",
        "settings.manage": "تغییر تنظیمات امتیاز",
        "admins.manage": "دادن و گرفتن مجوز",
      },
    },
  },
);
