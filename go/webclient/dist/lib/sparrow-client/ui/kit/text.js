import { template as _$template } from "@solidjs/web";
import { insert as _$insert } from "@solidjs/web";
import { memo as _$memo } from "@solidjs/web";
import { createComponent as _$createComponent } from "@solidjs/web";
import { ref as _$ref } from "@solidjs/web";
import { style as _$style } from "@solidjs/web";
import { setStyleProperty as _$setStyleProperty } from "@solidjs/web";
import { readShallow as _$readShallow } from "@solidjs/web";
import { className as _$className } from "@solidjs/web";
import { effect as _$effect } from "@solidjs/web";
import { setAttribute as _$setAttribute } from "@solidjs/web";
import { delegateEvents as _$delegateEvents } from "@solidjs/web";
var _tmpl$ = /* @__PURE__ */ _$template(`<div class=sp-code-block data-part=code-block><pre class=sp-code tabindex=0>`);
var _tmpl$2 = /* @__PURE__ */ _$template(`<div class=sp-code-block__bar><span class=sp-code-block__title></span><span class=sp-code-block__actions><!><!>`);
var _tmpl$3 = /* @__PURE__ */ _$template(`<span class=sp-code__line><span class=sp-code__text>`);
var _tmpl$4 = /* @__PURE__ */ _$template(`<span class=sp-code__num aria-hidden=true>`);
var _tmpl$5 = /* @__PURE__ */ _$template(`<span>`);
var _tmpl$6 = /* @__PURE__ */ _$template(`<span class=sp-code__error role=note><!><!>`);
var _tmpl$7 = /* @__PURE__ */ _$template(`<div class=sp-log__line><!><span class=sp-log__text>`);
var _tmpl$8 = /* @__PURE__ */ _$template(`<span class=sp-log__time>`);
var _tmpl$9 = /* @__PURE__ */ _$template(`<span class=sp-log__level>`);
var _tmpl$10 = /* @__PURE__ */ _$template(`<section class=sp-log data-part=log-viewer><div class=sp-log__stage><div class=sp-log__body role=log aria-live=off tabindex=0>`);
var _tmpl$11 = /* @__PURE__ */ _$template(`<header class=sp-log__head><h3 class=sp-log__title></h3><span class=sp-log__actions><!><!><!>`);
var _tmpl$12 = /* @__PURE__ */ _$template(`<div aria-hidden=true>`);
var _tmpl$13 = /* @__PURE__ */ _$template(`<div class=sp-log__empty>`);
var _tmpl$14 = /* @__PURE__ */ _$template(`<button type=button class="sp-btn sp-btn--sm sp-log__jump">Latest`);
var _tmpl$15 = /* @__PURE__ */ _$template(`<span class=sp-json__key><span class=sp-syn-p>:`);
var _tmpl$16 = /* @__PURE__ */ _$template(`<span class=sp-json__summary>`);
var _tmpl$17 = /* @__PURE__ */ _$template(`<span class=sp-tree__spacer>`);
var _tmpl$18 = /* @__PURE__ */ _$template(`<div class=sp-json data-part=json-view><!><!>`);
var _tmpl$19 = /* @__PURE__ */ _$template(`<span class=sp-json__copy>`);
var _tmpl$20 = /* @__PURE__ */ _$template(`<code>`);
var _tmpl$21 = /* @__PURE__ */ _$template(`<div class=sp-copy-block data-part=copy-block><div class=sp-copy-block__box><code class=sp-copy-block__text tabindex=0></code><!><!>`);
var _tmpl$22 = /* @__PURE__ */ _$template(`<span class=sp-copy-block__label>`);
/// <reference lib="dom" />
// Text and code (spec/ui.md section 3): code blocks with colours, a log viewer for streams, a JSON tree and a
// block of text to copy.
import { For, Show, createEffect, createMemo, createSignal, onCleanup } from "solid-js";
import { Toggle } from "@ui-sdk/solid/toggle";
import { Tree as TreeRoot, TreeGroup, TreeItem, TreeItemIndicator, TreeItemLabel } from "@ui-sdk/solid/tree";
import { copyText } from "./data.js";
import { def } from "./def.js";
import { applyErrors, highlight } from "./highlight.js";
import { Icon, IconButton, toJson } from "./kit.js";
import { windowed } from "./virtual.js";
const synClass = (t) => [t.kind ? `sp-syn-${t.kind}` : undefined, t.error ? "sp-syn-err" : undefined].filter(Boolean).join(" ") || undefined;
// ---------- code block ----------
export const CodeBlock = def("sparrow.code-block@1", (p) => {
	const first = () => p.startLine ?? 1;
	const lines = createMemo(() => {
		const tokens = highlight(p.code.replace(/\n$/, ""), p.language);
		const errors = (p.errors ?? []).map((e) => ({
			...e,
			line: e.line - first()
		}));
		return errors.length ? applyErrors(tokens, errors) : tokens;
	});
	const messages = (n) => (p.errors ?? []).filter((e) => e.line === n && e.message);
	var _el$ = _tmpl$();
	var _el$2 = _el$.firstChild;
	_$insert(_el$, (() => {
		var _c$ = _$memo(() => {
			return !p.bare;
		});
		return () => {
			return _c$() ? (() => {
				var _el$3 = _tmpl$2();
				var _el$4 = _el$3.firstChild;
				var _el$5 = _el$4.nextSibling;
				var _el$6 = _el$5.firstChild;
				var _el$7 = _el$6.nextSibling;
				_$insert(_el$4, () => {
					return p.title ?? p.language ?? "Code";
				});
				_$insert(_el$5, () => {
					return p.actions;
				}, _el$6);
				_$insert(_el$5, (() => {
					var _c$2 = _$memo(() => {
						return p.copy !== false;
					});
					return () => {
						return _c$2() ? _$createComponent(IconButton, {
							icon: "copy",
							size: "sm",
							label: "Copy code",
							onClick: () => void copyText(p.code)
						}) : void 0;
					};
				})(), _el$7);
				return _el$3;
			})() : void 0;
		};
	})(), _el$2);
	_$insert(_el$2, _$createComponent(For, {
		get each() {
			return lines();
		},
		children: (tokens, i) => [(() => {
			var _el$8 = _tmpl$3();
			var _el$9 = _el$8.firstChild;
			_$insert(_el$8, (() => {
				var _c$3 = _$memo(() => {
					return p.lineNumbers !== false;
				});
				return () => {
					return _c$3() ? (() => {
						var _el$10 = _tmpl$4();
						_$insert(_el$10, () => {
							return first() + i();
						});
						return _el$10;
					})() : void 0;
				};
			})(), _el$9);
			_$insert(_el$9, _$createComponent(For, {
				each: tokens,
				children: (t) => (() => {
					var _el$11 = _tmpl$5();
					_$insert(_el$11, () => {
						return t.text;
					});
					_$effect(() => _$readShallow(synClass(t)), (_v$, _$p) => {
						_$className(_el$11, _v$, _$p);
					});
					return _el$11;
				})()
			}));
			_$effect(() => !!(p.currentLine === first() + i()), (_v$) => {
				_el$8.classList.toggle("sp-code__line--current", _v$);
			});
			return _el$8;
		})(), _$createComponent(For, {
			get each() {
				return messages(first() + i());
			},
			children: (e) => (() => {
				var _el$12 = _tmpl$6();
				var _el$13 = _el$12.firstChild;
				var _el$14 = _el$13.nextSibling;
				_$insert(_el$12, _$createComponent(Icon, {
					name: "circle-alert",
					size: "sm"
				}), _el$13);
				_$insert(_el$12, () => {
					return e.message;
				}, _el$14);
				return _el$12;
			})()
		})]
	}));
	_$effect(() => {
		return {
			e: p.language,
			t: p.wrap ? "" : undefined,
			a: p.title ?? "Code",
			o: _$readShallow(p.maxHeight ? { "max-height": p.maxHeight } : undefined)
		};
	}, ({ e, t, a, o }, _p$) => {
		e !== _p$?.e && _$setAttribute(_el$, "data-language", e);
		t !== _p$?.t && _$setAttribute(_el$, "data-wrap", t);
		a !== _p$?.a && _$setAttribute(_el$2, "aria-label", a);
		_$style(_el$2, o, _p$?.o);
	});
	return _el$;
});
// ---------- log viewer ----------
const two = (n) => String(n).padStart(2, "0");
/** A log line's time as the reader's time of day; text that is not a time is shown as it is. */
export function logTime(at) {
	const d = at instanceof Date ? at : new Date(at);
	if (Number.isNaN(d.getTime())) return String(at);
	return `${two(d.getHours())}:${two(d.getMinutes())}:${two(d.getSeconds())}`;
}
/** Past this many lines, a log that does not wrap draws only the lines in view. */
const LOG_WINDOW_FROM = 300;
export const LogViewer = def("sparrow.log-viewer@1", (p) => {
	const [wrap, setWrap] = createSignal(!!p.wrap);
	const [following, setFollowing] = createSignal(p.follow !== false);
	let body;
	const windowedOn = () => !wrap() && p.entries.length > LOG_WINDOW_FROM;
	const win = windowed(() => p.entries.length, {
		size: 20,
		on: windowedOn
	});
	const shown = createMemo(() => {
		const r = win.range();
		return p.entries.slice(r.start, r.end).map((entry, k) => ({
			entry,
			n: r.start + k
		}));
	});
	createEffect(() => [
		p.entries.length,
		following(),
		wrap()
	], ([count, follow]) => {
		if (count === 0 || !follow || !body) return;
		body.scrollTop = body.scrollHeight;
		win.onScroll();
	});
	const onScroll = () => {
		win.onScroll();
		if (!body || p.follow === false) return;
		const near = body.scrollHeight - body.scrollTop - body.clientHeight <= 24;
		if (near !== following()) setFollowing(near);
	};
	const jump = () => {
		setFollowing(true);
		if (body) body.scrollTop = body.scrollHeight;
	};
	const all = () => p.entries.map((e) => p.timestamps && e.at !== undefined ? `${logTime(e.at)} ${e.text}` : e.text).join("\n");
	const line = (entry) => (() => {
		var _el$15 = _tmpl$7();
		var _el$16 = _el$15.firstChild;
		var _el$17 = _el$16.nextSibling;
		_$insert(_el$15, (() => {
			var _c$4 = _$memo(() => {
				return !!(p.timestamps && entry.at !== undefined);
			});
			return () => {
				return _c$4() ? (() => {
					var _el$18 = _tmpl$8();
					_$insert(_el$18, () => {
						return logTime(entry.at);
					});
					return _el$18;
				})() : void 0;
			};
		})(), _el$16);
		_$insert(_el$15, (() => {
			var _c$5 = _$memo(() => {
				return !!(entry.level === "warn" || entry.level === "error");
			});
			return () => {
				return _c$5() ? (() => {
					var _el$19 = _tmpl$9();
					_$insert(_el$19, () => {
						return entry.level === "warn" ? "WARN" : "ERROR";
					});
					return _el$19;
				})() : void 0;
			};
		})(), _el$17);
		_$insert(_el$17, () => {
			return entry.text;
		});
		_$effect(() => entry.level ?? "info", (_v$) => {
			_$setAttribute(_el$15, "data-level", _v$);
		});
		return _el$15;
	})();
	var _el$20 = _tmpl$10();
	var _el$21 = _el$20.firstChild;
	var _el$22 = _el$21.firstChild;
	_$insert(_el$20, (() => {
		var _c$6 = _$memo(() => {
			return !p.bare;
		});
		return () => {
			return _c$6() ? (() => {
				var _el$23 = _tmpl$11();
				var _el$24 = _el$23.firstChild;
				var _el$25 = _el$24.nextSibling;
				var _el$26 = _el$25.firstChild;
				var _el$27 = _el$26.nextSibling;
				var _el$28 = _el$27.nextSibling;
				_$insert(_el$24, () => {
					return p.title ?? "Output";
				});
				_$insert(_el$25, () => {
					return p.actions;
				}, _el$26);
				_$insert(_el$25, _$createComponent(Toggle, {
					class: "sp-btn sp-btn--sm sp-btn--ghost sp-log__wrap",
					get pressed() {
						return wrap();
					},
					onPressedChange: (on) => setWrap(on),
					get children() {
						return [_$createComponent(Icon, {
							name: "wrap-text",
							size: "sm"
						}), "Wrap"];
					}
				}), _el$27);
				_$insert(_el$25, (() => {
					var _c$9 = _$memo(() => {
						return p.copy !== false;
					});
					return () => {
						return _c$9() ? _$createComponent(IconButton, {
							icon: "copy",
							size: "sm",
							label: "Copy the log",
							get disabled() {
								return p.entries.length === 0;
							},
							onClick: () => void copyText(all(), "Log copied")
						}) : void 0;
					};
				})(), _el$28);
				return _el$23;
			})() : void 0;
		};
	})(), _el$21);
	_el$22.addEventListener("scroll", onScroll);
	_$ref(() => {
		return (el) => {
			body = el;
			win.attach(el);
		};
	}, _el$22);
	_$insert(_el$22, (() => {
		var _c$7 = _$memo(() => {
			return p.entries.length > 0;
		});
		return () => {
			return _c$7() ? [
				_$createComponent(Show, {
					get when() {
						return win.range().before > 0;
					},
					get children() {
						var _el$29 = _tmpl$12();
						_$effect(() => `${win.range().before}px`, (_v$) => {
							_$setStyleProperty(_el$29, "height", _v$);
						});
						return _el$29;
					}
				}),
				_$createComponent(For, {
					get each() {
						return shown();
					},
					keyed: (x) => x.entry.id ?? x.n,
					children: (x) => line(x().entry)
				}),
				_$createComponent(Show, {
					get when() {
						return win.range().after > 0;
					},
					get children() {
						var _el$30 = _tmpl$12();
						_$effect(() => `${win.range().after}px`, (_v$) => {
							_$setStyleProperty(_el$30, "height", _v$);
						});
						return _el$30;
					}
				})
			] : (() => {
				var _el$31 = _tmpl$13();
				_$insert(_el$31, () => {
					return p.empty ?? "No output yet.";
				});
				return _el$31;
			})();
		};
	})());
	_$insert(_el$21, (() => {
		var _c$8 = _$memo(() => {
			return !!(p.follow !== false && !following() && p.entries.length > 0);
		});
		return () => {
			return _c$8() ? (() => {
				var _el$32 = _tmpl$14();
				var _el$33 = _el$32.firstChild;
				_el$32._$$click = jump;
				_$insert(_el$32, _$createComponent(Icon, {
					name: "arrow-down",
					size: "sm"
				}), _el$33);
				return _el$32;
			})() : void 0;
		};
	})(), null);
	_$effect(() => {
		return {
			e: !!p.bare,
			t: wrap() ? "" : undefined,
			a: following() ? "" : undefined,
			o: p.label ?? "Log",
			i: p.height ?? "320px"
		};
	}, ({ e, t, a, o, i }, _p$) => {
		e !== _p$?.e && _el$20.classList.toggle("sp-log--bare", e);
		t !== _p$?.t && _$setAttribute(_el$20, "data-wrap", t);
		a !== _p$?.a && _$setAttribute(_el$20, "data-following", a);
		o !== _p$?.o && _$setAttribute(_el$22, "aria-label", o);
		i !== _p$?.i && _$setStyleProperty(_el$22, "height", i);
	});
	return _el$20;
});
const isBranch = (v) => typeof v === "object" && v !== null && !(v instanceof Uint8Array) && !(v instanceof Date);
function jsonNodes(value, path = "") {
	if (!isBranch(value)) return [];
	const entries = Array.isArray(value) ? value.map((v, i) => [String(i), v]) : Object.entries(value);
	return entries.map(([k, v]) => {
		const id = `${path}/${k.replace(/~/g, "~0").replace(/\//g, "~1")}`;
		return {
			id,
			key: k,
			value: v,
			children: isBranch(v) ? jsonNodes(v, id) : undefined
		};
	});
}
function leafText(v) {
	if (typeof v === "string") return {
		text: JSON.stringify(v),
		kind: "s"
	};
	if (typeof v === "number" || typeof v === "bigint") return {
		text: String(v),
		kind: "n"
	};
	if (typeof v === "boolean" || v === null || v === undefined) return {
		text: String(v),
		kind: "k"
	};
	return {
		text: toJson(v),
		kind: undefined
	};
}
const summary = (v) => Array.isArray(v) ? `[${v.length}]` : `{${Object.keys(v).length}}`;
export const JsonView = def("sparrow.json-view@1", (p) => {
	const nodes = createMemo(() => jsonNodes(p.value));
	const startOpen = () => {
		const out = [];
		const walk = (ns, depth) => {
			if (depth >= (p.open ?? 1)) return;
			for (const n of ns) if (n.children) out.push(n.id), walk(n.children, depth + 1);
		};
		walk(nodes(), 1);
		return out;
	};
	const [expanded, setExpanded] = createSignal(startOpen());
	const items = createMemo(() => {
		const conv = (ns) => ns.map((n) => ({
			value: n.id,
			label: n.key,
			children: n.children && conv(n.children)
		}));
		return conv(nodes());
	});
	function Nodes(q) {
		return _$createComponent(For, {
			get each() {
				return q.nodes;
			},
			children: (n) => _$createComponent(TreeItem, {
				class: "sp-tree__item sp-json__item",
				get value() {
					return n.id;
				},
				get label() {
					return n.key;
				},
				get branch() {
					return n.children !== undefined;
				},
				get children() {
					return [_$createComponent(TreeItemLabel, {
						class: "sp-tree__row sp-json__row",
						get children() {
							return [
								_$createComponent(Show, {
									get when() {
										return n.children !== undefined;
									},
									get fallback() {
										return _tmpl$17();
									},
									get children() {
										return _$createComponent(TreeItemIndicator, {
											class: "sp-tree__indicator",
											get children() {
												return _$createComponent(Icon, {
													name: "chevron-right",
													size: "sm"
												});
											}
										});
									}
								}),
								(() => {
									var _el$34 = _tmpl$15();
									var _el$35 = _el$34.firstChild;
									_$insert(_el$34, () => {
										return n.key;
									}, _el$35);
									return _el$34;
								})(),
								_$createComponent(Show, {
									get when() {
										return n.children !== undefined;
									},
									get fallback() {
										const l = leafText(n.value);
										var _el$38 = _tmpl$5();
										_$insert(_el$38, () => {
											return l.text;
										});
										_$effect(() => _$readShallow(["sp-json__value", l.kind && `sp-syn-${l.kind}`]), (_v$, _$p) => {
											_$className(_el$38, _v$, _$p);
										});
										return _el$38;
									},
									get children() {
										var _el$36 = _tmpl$16();
										_$insert(_el$36, () => {
											return summary(n.value);
										});
										return _el$36;
									}
								})
							];
						}
					}), _$createComponent(Show, {
						get when() {
							return n.children?.length;
						},
						get children() {
							return _$createComponent(TreeGroup, {
								class: "sp-tree__group",
								get children() {
									return _$createComponent(Nodes, { get nodes() {
										return n.children;
									} });
								}
							});
						}
					})];
				}
			})
		});
	}
	var _el$39 = _tmpl$18();
	var _el$40 = _el$39.firstChild;
	var _el$41 = _el$40.nextSibling;
	_$insert(_el$39, (() => {
		var _c$10 = _$memo(() => {
			return p.copy !== false;
		});
		return () => {
			return _c$10() ? (() => {
				var _el$42 = _tmpl$19();
				_$insert(_el$42, _$createComponent(IconButton, {
					icon: "copy",
					size: "sm",
					label: "Copy JSON",
					onClick: () => void copyText(toJson(p.value, 2))
				}));
				return _el$42;
			})() : void 0;
		};
	})(), _el$40);
	_$insert(_el$39, (() => {
		var _c$11 = _$memo(() => {
			return !!isBranch(p.value);
		});
		return () => {
			return _c$11() ? _$createComponent(TreeRoot, {
				class: "sp-tree sp-json__tree",
				get "aria-label"() {
					return p.label ?? "JSON";
				},
				get items() {
					return items();
				},
				get expanded() {
					return expanded();
				},
				onExpandedChange: (ids) => setExpanded(ids),
				get children() {
					return _$createComponent(Nodes, { get nodes() {
						return nodes();
					} });
				}
			}) : (() => {
				const l = leafText(p.value);
				var _el$43 = _tmpl$20();
				_$insert(_el$43, () => {
					return l.text;
				});
				_$effect(() => _$readShallow(["sp-json__value", l.kind && `sp-syn-${l.kind}`]), (_v$, _$p) => {
					_$className(_el$43, _v$, _$p);
				});
				return _el$43;
			})();
		};
	})(), _el$41);
	return _el$39;
});
// ---------- copy block ----------
export const CopyBlock = def("sparrow.copy-block@1", (p) => {
	const [shown, setShown] = createSignal(false);
	let timer;
	onCleanup(() => clearTimeout(timer));
	const hidden = () => !!p.secret && !shown();
	var _el$44 = _tmpl$21();
	var _el$45 = _el$44.firstChild;
	var _el$46 = _el$45.firstChild;
	var _el$47 = _el$46.nextSibling;
	var _el$48 = _el$47.nextSibling;
	_$insert(_el$44, (() => {
		var _c$12 = _$memo(() => {
			return !!p.label;
		});
		return () => {
			return _c$12() ? (() => {
				var _el$49 = _tmpl$22();
				_$insert(_el$49, () => {
					return p.label;
				});
				return _el$49;
			})() : void 0;
		};
	})(), _el$45);
	_$insert(_el$46, (() => {
		var _c$13 = _$memo(() => {
			return !!hidden();
		});
		return () => {
			return _c$13() ? "•".repeat(Math.min(24, Math.max(8, p.text.length))) : p.text;
		};
	})());
	_$insert(_el$45, (() => {
		var _c$14 = _$memo(() => {
			return !!p.secret;
		});
		return () => {
			return _c$14() ? _$createComponent(IconButton, {
				get icon() {
					return shown() ? "eye-off" : "eye";
				},
				size: "sm",
				get label() {
					return shown() ? "Hide" : "Show";
				},
				onClick: () => {
					setShown(!shown());
					clearTimeout(timer);
					// Shown text hides itself again after a minute.
					if (!shown()) return;
					timer = setTimeout(() => setShown(false), 6e4);
				}
			}) : void 0;
		};
	})(), _el$47);
	_$insert(_el$45, _$createComponent(IconButton, {
		icon: "copy",
		size: "sm",
		get label() {
			return _$memo(() => {
				return !!p.label;
			})() ? `Copy ${p.label}` : "Copy";
		},
		onClick: () => void copyText(p.text)
	}), _el$48);
	_$effect(() => {
		return {
			e: p.multiline ? "" : undefined,
			t: p.label
		};
	}, ({ e, t }, _p$) => {
		e !== _p$?.e && _$setAttribute(_el$44, "data-multiline", e);
		t !== _p$?.t && _$setAttribute(_el$46, "aria-label", t);
	});
	return _el$44;
});
_$delegateEvents(["click"]);
