// What the pages share: the session as the server has it, and the file that
// is looked at.
import { get, post } from "./api.js";

export const state = { meta: null, session: null, path: "" };

export async function load() {
  state.meta ??= await get("meta");
  state.session = await get("session");
  const files = state.session.files;
  if (!files.some((f) => f.path === state.path)) {
    state.path = (files.find((f) => f.open > 0) ?? files[0])?.path ?? "";
  }
}

export const current = () => state.session.files.find((f) => f.path === state.path);

let refresh = () => {};
export const onchange = (f) => { refresh = f; };

// act sends something that changes the session, and draws the page again.
export async function act(what, body = {}) {
  let out;
  try {
    out = await post(what, body);
  } catch (err) {
    trouble(err);
    return null;
  }
  trouble(null);
  await refresh();
  return out;
}

export function trouble(err) {
  const p = document.getElementById("trouble");
  p.hidden = !err;
  p.textContent = err?.message ?? "";
}
