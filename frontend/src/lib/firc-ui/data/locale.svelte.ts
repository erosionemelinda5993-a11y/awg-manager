// awgm: язык — настройка панели, свой выбор и localStorage mt-c не используются.
import { locale as panelLocale } from "$lib/i18n/locale.svelte";

import ru from "../locales/ru.json" with { type: "json" };
import zh from "../locales/zh.json" with { type: "json" };

export const locales: Record<string, Record<string, string>> = { en: {}, ru, "zh-CN": zh };

export const locale = panelLocale;
const translation = $derived(locales[panelLocale.current] ?? {});

export function t(key: string) {
  return translation[key] ?? key;
}
