/** The pages of this visit, the newest last. The browser does not tell whether "back" stays on the site, so we count ourselves. */
let trail: string[] = [];

export function visit(path: string) {
  if (trail.at(-1) === path) return;
  // Going back shows the page before this one again.
  if (trail.at(-2) === path) trail.pop();
  else trail.push(path);
}
export const forget = () => (trail = []);

/** Pages that nobody wants to return to: they are done, or they send people away again. */
const passed = /^\/(login|register|verify-email|forgot-password|reset-password|cats\/pay|cats\/result)(\/|$)/;
export function canGoBack() {
  const last = trail.at(-2);
  return last !== undefined && !passed.test(last);
}
