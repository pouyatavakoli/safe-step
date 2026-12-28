/** The scoring settings that admins can change, with their limits from docs/RULES.md. */
export const settingRules: Record<string, { min: number; whole?: boolean }> = {
  trust_max: { min: 0.25 },
  half_life_days: { min: 1, whole: true },
  min_ratings: { min: 1, whole: true },
  min_confirmations: { min: 1, whole: true },
  ban_base_days: { min: 1, whole: true },
  max_timed_bans: { min: 1, whole: true },
  min_karma_to_apply: { min: 1, whole: true },
};

export function settingAllows(key: string, value: number): boolean {
  const rule = settingRules[key];
  return rule !== undefined && Number.isFinite(value) && value >= rule.min && (!rule.whole || Number.isInteger(value));
}
