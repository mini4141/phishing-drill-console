import { browser } from '$app/environment';

const KEY = 'drill.token';
let token = $state<string | null>(browser ? sessionStorage.getItem(KEY) : null);

/** Admin session (runes state; persisted for the browser tab). */
export const session = {
  get token() {
    return token;
  },
  login(t: string) {
    token = t;
    sessionStorage.setItem(KEY, t);
  },
  logout() {
    token = null;
    sessionStorage.removeItem(KEY);
  }
};
