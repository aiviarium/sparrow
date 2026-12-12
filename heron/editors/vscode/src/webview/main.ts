import type { Block, CrumbV, FromWebview, Overlay, Page, ToWebview } from "../hub/protocol";
import { attrs, avatar, badge, checkMenu, commandBar, h, icon, menu, picture, plainButton, problem, say, skeleton, time, to } from "./dom";
import { fill, idsIn, sweep } from "./draw";
import { fillOptions } from "./form";
import { embedOf, resize, toFrame, watchTheme } from "./frames";

declare function acquireVsCodeApi(): { postMessage(m: FromWebview): void; setState(o: unknown): void };
const host = acquireVsCodeApi();
const send = say.send = (m: FromWebview) => host.postMessage(m);
to.open = (url) => send({ t: "external", url });
to.goto = (t) => send({ t: "goto", facet: t.facet, view: t.view, ...(t.input ? { input: t.input } : {}) });

const root = document.getElementById("page")!;
const top = h("div", "top");
const body = h("div", "view");
const foot = h("div", "foot");
root.append(top, body, foot);

function projectButton(c: CrumbV, heading = false) {
  const open = () => send({ t: "place", at: c.at });
  const mark = heading ? undefined : c.icon;
  if (!c.siblings.length) return plainButton(c.title, mark, open, "btn quiet");
  const pick = plainButton(c.title, mark, () => menu(pick, [
    { label: `Open ${c.title}`, icon: "home", on: open },
    ...c.siblings.map((s) => ({ label: s.title, icon: s.icon, on: () => send({ t: "place", at: s.at }) })),
  ]), "btn quiet project", "Switch Project…");
  pick.append(icon("chevron-down"));
  return attrs(pick, { "aria-label": `Switch project from ${c.title}`, "aria-haspopup": "menu", "aria-expanded": "false" });
}

function header(p: Page) {
  const trail = attrs(h("nav", "crumbs"), { "aria-label": "Location" });
  const crumbs = p.crumbs ?? [];
  const current = crumbs.at(-1);
  const sameTitle = current?.title === p.title;
  const choose = (c: CrumbV) => {
    const pick = plainButton("", "chevron-down", () => menu(pick, c.siblings.map((s) => ({
      label: s.title, icon: s.icon, current: s.at === c.at, on: () => send({ t: "place", at: s.at }),
    }))), "btn quiet icon-only", "Other places");
    return pick;
  };
  for (const c of sameTitle ? crumbs.slice(0, -1) : crumbs) {
    if (trail.children.length) trail.append(icon("chevron-right"));
    if (c.project) {
      trail.append(projectButton(c));
      continue;
    }
    trail.append(plainButton(c.title, c.icon, () => send({ t: "place", at: c.at }), "btn quiet"));
    if (c.siblings.length) trail.append(choose(c));
  }
  const hd = p.heading;
  const meta = hd && h("div", "meta", hd.status && badge(hd.status), ...(hd.badges ?? []).map(badge), hd.person, hd.time && time(hd.time));
  const subtitle = hd?.subtitle ?? p.subtitle;
  const title = sameTitle && current?.project ? projectButton(current, true) : p.title;
  // The first record may already name the entry. Keep the trail and all
  // commands, but only one heading for the same thing.
  let lead: Block | undefined = p.body[0];
  while (lead) {
    if (lead.t === "view") lead = lead.body[0];
    else if (lead.t === "show" && !lead.list) lead = lead.items[0]?.each[0];
    else break;
  }
  const named = lead?.t === "record" && !lead.head && lead.heading?.title === p.title;
  const omit = named && !hd && !subtitle && !sameTitle;
  const head = !omit && h("header", "heading", hd?.image ? picture(hd.image) : hd?.person ? avatar(hd.person) : p.icon && icon(p.icon),
    h("div", "titles", h("h1", "title", title, sameTitle && !current?.project && !!current?.siblings.length && choose(current)), subtitle && h("div", "subtitle", subtitle), meta),
    commandBar(p.actions));
  top.replaceChildren(h("div", "", !!trail.children.length && trail, omit && !!p.actions.length && commandBar(p.actions), head, p.summary && h("p", "summary", p.summary), p.said && h("p", "said", p.said)));
}

const dialogs = new Map<string, HTMLDialogElement>();
function overlay(o: Overlay) {
  let d = dialogs.get(o.id);
  if (!d) {
    d = document.createElement("dialog");
    d.className = o.kind;
    const close = () => send({ t: "close", id: o.id });
    d.addEventListener("cancel", (e) => (e.preventDefault(), close()));
    d.addEventListener("sparrow-close", close);
    d.append(h("header", "", o.icon && icon(o.icon), h("h2"), plainButton("", "close", close, "btn quiet icon-only", "Close")), h("div", "dialog-body"));
    dialogs.set(o.id, d);
    document.body.append(d);
  }
  d.querySelector("h2")!.textContent = o.title;
  d.setAttribute("aria-label", o.title);
  fill(d.lastElementChild as HTMLElement, [o.block]);
  if (!d.open) d.showModal();
  if (d.contains(document.activeElement) && !d.dataset.started) {
    const field = d.querySelector<HTMLElement>("input:enabled,textarea:enabled,select:enabled");
    if (field) {
      field.focus();
      d.dataset.started = "true";
    }
  }
}

let previousHead = "";
function page(p: Page) {
  root.className = p.fill ? "fill" : p.width ?? "";
  const { body: blocks, overlays, ...head } = p;
  const signature = JSON.stringify(head);
  if (signature !== previousHead) {
    header(p);
    previousHead = signature;
  }
  fill(body, blocks);
  body.classList.toggle("single-form", blocks.length === 1 && blocks[0].t === "form" && blocks[0].label === p.title);
  foot.replaceChildren();
  const reopen = () => send({ t: "reopen" });
  if (p.failed) foot.append(problem(p.failed, () => send({ t: "signIn" }), reopen));
  else if (p.ended) foot.append(h("p", "ended", p.ended, " ", plainButton("Try again", "refresh", reopen)));
  else if (p.loading) foot.append(skeleton("rows"));
  for (const [id, d] of [...dialogs].reverse()) if (!overlays.some((o) => o.id === id)) {
    d.close();
    d.remove();
    dialogs.delete(id);
  }
  overlays.forEach(overlay);
  sweep(idsIn(p));
  checkMenu();
}

let scroll: ReturnType<typeof setTimeout>;
window.addEventListener("scroll", () => {
  clearTimeout(scroll);
  scroll = setTimeout(() => send({ t: "scroll", top: window.scrollY }), 150);
});
window.addEventListener("message", (e: MessageEvent<ToWebview>) => {
  const from = embedOf(e.source);
  if (from !== undefined) return send({ t: "bridge", id: from, msg: e.data });
  const m = e.data;
  switch (m?.t) {
    case "page":
      page(m.page);
      if (m.scroll !== undefined) window.scrollTo(0, m.scroll);
      break;
    case "target": host.setState({ target: m.target }); break;
    case "focus": document.querySelector<HTMLElement>(`[data-f="${CSS.escape(m.id)}"]`)?.focus(); break;
    case "frame": toFrame(m.id, m.msg); break;
    case "resize": resize(m.id, m.height); break;
    case "options": fillOptions(m.id, m.entry, m.options, m.search); break;
  }
});
watchTheme((theme) => send({ t: "theme", theme }));
send({ t: "ready" });
