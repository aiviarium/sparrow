/// <reference lib="dom" />
// A page for every sparrow.*@1 part: its states and sizes, controlled and uncontrolled use, and what its keys do.
// The props table under each page comes from kit/types.ts (props-data.ts). test/playground.test.ts fails while a
// registered part has no page here.

import { For, Show, createSignal } from 'solid-js';
import type { JSX } from '@solidjs/web';
import {
  Avatar,
  AvatarStack,
  Badge,
  Button,
  Chip,
  Count,
  Identicon,
  InfoTip,
  Kbd,
  Progress,
  Skeleton,
  Spinner,
  StatusDot,
  Tooltip,
  Truncate,
  Callout,
  Confirm,
  Controls,
  Dialog,
  Empty,
  Field,
  Flow,
  Form,
  Icon,
  IconButton,
  Menu,
  Prompt,
  Props,
  Rows,
  Stat,
  State,
  Table,
  Toasts,
  Value,
  shellUi,
  type FieldSpec,
  type KitParts,
  type MenuItem,
  type Sort,
  type Toast,
  type Tone,
} from '../kit/index.js';

export interface Demo {
  title: string;
  /** What to try: keys, states, what changes. */
  note?: string;
  render: () => JSX.Element;
}

export interface Page {
  group: 'Basics' | 'Data' | 'Fields' | 'Overlays';
  /** What the part is for, in a sentence. */
  about: string;
  demos: Demo[];
}

const ui = shellUi('playground');
const TONES: Tone[] = ['neutral', 'info', 'ok', 'warn', 'danger'];
const say = (title: string) => () => ui.toast({ title });
const MENU: MenuItem[] = [
  { label: 'Open', icon: 'external', run: say('Open') },
  { label: 'Rename', icon: 'file', run: say('Rename') },
  { label: 'Disabled', disabled: true, run: () => {} },
  { label: 'Delete', icon: 'trash', danger: true, run: say('Delete') },
];

const row = (...children: JSX.Element[]) => <div class="pg-row">{children}</div>;
const hueOfTag = (t: string) => (['sky', 'teal', 'mint', 'amber'] as const)[t.length % 4];

interface Machine {
  id: string;
  name: string;
  state: string;
  cpu: number;
  memory: number;
  created: string;
}

export const MACHINES: Machine[] = [
  { id: 'm1', name: 'build-01', state: 'running', cpu: 4, memory: 8 * 2 ** 30, created: '2026-10-02' },
  { id: 'm2', name: 'db-primary', state: 'running', cpu: 8, memory: 32 * 2 ** 30, created: '2026-08-14' },
  { id: 'm3', name: 'staging-web', state: 'stopped', cpu: 2, memory: 4 * 2 ** 30, created: '2026-11-20' },
  { id: 'm4', name: 'gpu-lab', state: 'error', cpu: 16, memory: 64 * 2 ** 30, created: '2026-06-30' },
];

const STATE_TONE: Record<string, Tone> = { running: 'ok', stopped: 'neutral', error: 'danger' };

/** One field of every kind, for the form and the control pages. */
export const SAMPLE_FIELDS: FieldSpec[] = [
  { key: 'name', kind: 'text', required: true, placeholder: 'build-01', help: 'Lowercase letters, digits and dashes.' },
  { key: 'notes', kind: 'longtext' },
  { key: 'cpu', kind: 'number', min: 1, max: 32, unit: 'cores' },
  { key: 'autostart', kind: 'boolean', title: 'Start with the host' },
  { key: 'size', kind: 'enum', options: [{ value: 's', label: 'Small' }, { value: 'm', label: 'Medium' }, { value: 'l', label: 'Large' }], segmented: true },
  { key: 'region', kind: 'enum', options: [{ value: 'eu', label: 'Europe' }, { value: 'us', label: 'United States' }, { value: 'ap', label: 'Asia Pacific' }] },
  { key: 'token', kind: 'secret' },
  { key: 'expires', kind: 'date' },
  { key: 'backupAt', kind: 'datetime' },
  { key: 'disk', kind: 'bytes' },
  { key: 'tags', kind: 'tags' },
  { key: 'labels', kind: 'json' },
];

const SAMPLE_VALUES: Record<string, unknown> = {
  text: 'build-01',
  longtext: 'A machine for CI builds.\nRebuilt weekly.',
  number: 4,
  boolean: true,
  enum: 'm',
  secret: '',
  date: '2026-12-31',
  datetime: new Date('2026-12-01T03:00:00Z'),
  bytes: 20 * 2 ** 30,
  tags: ['ci', 'linux'],
  json: { team: 'infra' },
};

function controlPage(kind: string): Page {
  const spec = SAMPLE_FIELDS.find((f) => f.kind === kind)!;
  return {
    group: 'Fields',
    about: `The ${kind} control a form draws for a field of kind "${kind}". Every control takes the same props.`,
    demos: [
      {
        title: 'Controlled',
        note: 'The value below follows every change.',
        render: () => {
          const C = Controls[kind]!;
          const [v, setV] = createSignal<unknown>(SAMPLE_VALUES[kind]);
          return (
            <div class="pg-stack">
              <Field label={spec.title ?? spec.key} for={`pg-${kind}`} help={spec.help}>
                <C id={`pg-${kind}`} spec={spec} value={v()} onChange={setV} />
              </Field>
              <code class="pg-out">{JSON.stringify(v())}</code>
            </div>
          );
        },
      },
      {
        title: 'Invalid and read-only',
        render: () => {
          const C = Controls[kind]!;
          return (
            <div class="pg-stack">
              <Field label="Invalid" for={`pg-${kind}-bad`} error="This needs a value.">
                <C id={`pg-${kind}-bad`} spec={spec} value={SAMPLE_VALUES[kind]} onChange={() => {}} invalid />
              </Field>
              <Field label="Read-only" for={`pg-${kind}-ro`}>
                <C id={`pg-${kind}-ro`} spec={{ ...spec, readOnly: true }} value={SAMPLE_VALUES[kind]} onChange={() => {}} />
              </Field>
            </div>
          );
        },
      },
    ],
  };
}

export const PAGES: Record<keyof KitParts, Page> = {
  'sparrow.icon@1': {
    group: 'Basics',
    about: 'A Lucide icon by name, drawn in the current text colour.',
    demos: [
      { title: 'Sizes', render: () => row(<Icon name="server" size="sm" />, <Icon name="server" />) },
      { title: 'Some names', render: () => row(...['home', 'search', 'sliders', 'folder', 'users', 'trash', 'check', 'x', 'plus', 'refresh'].map((n) => <Icon name={n} />)) },
    ],
  },
  'sparrow.button@1': {
    group: 'Basics',
    about: 'A button with a label, and an icon if it helps.',
    demos: [
      { title: 'Variants', render: () => row(<Button>Default</Button>, <Button variant="primary">Primary</Button>, <Button variant="ghost">Ghost</Button>, <Button variant="danger">Delete</Button>) },
      { title: 'Sizes and icons', render: () => row(<Button size="sm" icon="plus">Small</Button>, <Button icon="plus">Medium</Button>, <Button icon="refresh" variant="ghost" size="sm">Refresh</Button>) },
      {
        title: 'Busy and disabled',
        note: 'Press the first one: it stays busy for a second and ignores presses meanwhile.',
        render: () => {
          const [busy, setBusy] = createSignal(false);
          const run = () => {
            setBusy(true);
            setTimeout(() => setBusy(false), 1000);
          };
          return row(
            <Button variant="primary" busy={busy()} onClick={run}>
              Save
            </Button>,
            <Button disabled>Disabled</Button>,
          );
        },
      },
    ],
  },
  'sparrow.icon-button@1': {
    group: 'Basics',
    about: 'A button that is only an icon. Its label is read out and shown as a tooltip.',
    demos: [
      { title: 'Variants', render: () => row(<IconButton icon="copy" label="Edit" />, <IconButton icon="plus" label="Add" variant="primary" />, <IconButton icon="refresh" label="Refresh" variant="ghost" />, <IconButton icon="trash" label="Delete" variant="danger" />) },
      { title: 'Small, busy and disabled', render: () => row(<IconButton icon="copy" label="Edit" size="sm" />, <IconButton icon="refresh" label="Refresh" busy />, <IconButton icon="trash" label="Delete" disabled />) },
    ],
  },
  'sparrow.menu@1': {
    group: 'Overlays',
    about: 'A button that opens a list of actions. On a phone the list is a bottom sheet.',
    demos: [
      { title: 'Icon trigger', note: 'Arrow keys move, Enter runs, Esc closes. Disabled items are skipped.', render: () => row(<Menu items={MENU} />) },
      { title: 'Labelled trigger', render: () => row(<Menu items={MENU} label="Actions" icon="chevron-down" />) },
    ],
  },
  'sparrow.badge@1': {
    group: 'Basics',
    about: 'A short label with a tone: a count, a kind, a flag.',
    demos: [{ title: 'Tones', render: () => row(...TONES.map((t) => <Badge tone={t}>{t}</Badge>)) }],
  },
  'sparrow.state@1': {
    group: 'Basics',
    about: 'A status with a dot: running, stopped, failing.',
    demos: [{ title: 'Tones', render: () => row(...TONES.map((t) => <State tone={t}>{t}</State>)) }],
  },
  'sparrow.callout@1': {
    group: 'Basics',
    about: 'A note in the flow of a page, with a tone, a title and actions.',
    demos: [
      {
        title: 'Tones',
        render: () => (
          <div class="pg-stack">
            <Callout title="Info">The hub restarts its modules after an update.</Callout>
            <Callout tone="ok" title="Saved">The profile is in use on 3 machines.</Callout>
            <Callout tone="warn" title="Certificate expires in 6 days" actions={<Button size="sm">Renew</Button>}>
              Renew it before it lapses, or peers stop trusting this hub.
            </Callout>
            <Callout tone="danger" title="The nest is unreachable" />
          </div>
        ),
      },
    ],
  },
  'sparrow.empty@1': {
    group: 'Basics',
    about: 'What a list or page shows while it has nothing, with the way to add the first thing.',
    demos: [
      {
        title: 'With an action',
        render: () => (
          <Empty icon="server" title="No machines yet" actions={<Button variant="primary" icon="plus">Make a machine</Button>}>
            Make one with a provisioner: a container or a VM on a nest.
          </Empty>
        ),
      },
    ],
  },
  'sparrow.stat@1': {
    group: 'Data',
    about: 'One figure with a label, and a hint or a tone.',
    demos: [
      {
        title: 'Tones and hints',
        render: () => (
          <div class="pg-grid">
            <Stat label="Machines" value="24" hint="3 stopped" />
            <Stat label="Status" value="connected" tone="ok" />
            <Stat label="Failed jobs" value="2" tone="danger" hint="last hour" />
          </div>
        ),
      },
    ],
  },
  'sparrow.props@1': {
    group: 'Data',
    about: 'Labelled values, for the details of one thing.',
    demos: [
      {
        title: 'Details',
        render: () => (
          <Props
            items={[
              { label: 'Hub', value: 'https://hub.example.org', mono: true },
              { label: 'Principal', value: 'user:ada', mono: true },
              { label: 'Transport', value: 'WebTransport' },
              { label: 'Since', value: '2 hours ago' },
            ]}
          />
        ),
      },
    ],
  },
  'sparrow.rows@1': {
    group: 'Data',
    about: 'A list of things to open, each with an icon, a sub line, something at the end and a menu.',
    demos: [
      {
        title: 'Rows',
        note: 'Rows open with Enter or a click; the menu opens with its button, a right click, or a long press on a phone.',
        render: () => (
          <Rows
            items={MACHINES.map((m) => ({
              id: m.id,
              label: m.name,
              sub: `${m.cpu} cores`,
              icon: 'server',
              tone: STATE_TONE[m.state],
              end: <State tone={STATE_TONE[m.state] ?? 'neutral'}>{m.state}</State>,
              onOpen: say(`Open ${m.name}`),
              menu: MENU,
            }))}
          />
        ),
      },
      { title: 'Empty', render: () => <Rows items={[]} empty={<Empty title="Nothing here" />} /> },
    ],
  },
  'sparrow.table@1': {
    group: 'Data',
    about: 'Rows and columns, sortable and selectable, with values drawn by their field kind.',
    demos: [
      {
        title: 'Sort, select and open',
        note: 'Press a column title to sort; a third press clears it. The checkboxes select; the menu is per row.',
        render: () => {
          const [sort, setSort] = createSignal<Sort | undefined>({ key: 'name', dir: 'asc' });
          const [selected, setSelected] = createSignal<string[]>([]);
          const rows = () => {
            const s = sort();
            if (!s) return MACHINES;
            const k = s.key as keyof Machine;
            return [...MACHINES].sort((a, b) => (a[k] < b[k] ? -1 : a[k] > b[k] ? 1 : 0) * (s.dir === 'asc' ? 1 : -1));
          };
          return (
            <div class="pg-stack">
              <Table
                rows={rows()}
                key={(r: Machine) => r.id}
                columns={[
                  { key: 'name', title: 'Name', sortable: true },
                  { key: 'state', title: 'State', render: (r: Machine) => <State tone={STATE_TONE[r.state] ?? 'neutral'}>{r.state}</State> },
                  { key: 'cpu', title: 'CPU', sortable: true, align: 'end', spec: { key: 'cpu', kind: 'number', unit: 'cores' } },
                  { key: 'memory', title: 'Memory', sortable: true, align: 'end', spec: { key: 'memory', kind: 'bytes' } },
                  { key: 'created', title: 'Created', spec: { key: 'created', kind: 'date' } },
                ]}
                sort={sort()}
                onSort={setSort}
                selected={selected()}
                onSelect={setSelected}
                onOpen={(r: Machine) => ui.toast({ title: `Open ${r.name}` })}
                menu={() => MENU}
              />
              <code class="pg-out">selected: {JSON.stringify(selected())}</code>
            </div>
          );
        },
      },
      {
        title: 'Reorder',
        note: 'Drag a row by its handle, or focus the handle and use the arrow keys.',
        render: () => {
          const [order, setOrder] = createSignal(MACHINES.map((m) => m.id));
          const rows = () => order().map((id) => MACHINES.find((m) => m.id === id)!);
          return <Table rows={rows()} key={(r: Machine) => r.id} columns={[{ key: 'name', title: 'Name' }, { key: 'state', title: 'State' }]} onReorder={setOrder} />;
        },
      },
    ],
  },
  'sparrow.value@1': {
    group: 'Data',
    about: 'A value drawn by its field kind, read-only: bytes, dates, booleans, secrets.',
    demos: [
      {
        title: 'Kinds',
        render: () => (
          <Props
            items={SAMPLE_FIELDS.filter((f) => f.kind !== 'longtext').map((f) => ({
              label: `${f.kind}`,
              value: <Value spec={f} value={f.kind === 'enum' ? (f.options?.[1]?.value ?? '') : SAMPLE_VALUES[f.kind]} />,
            }))}
          />
        ),
      },
    ],
  },
  'sparrow.field@1': {
    group: 'Fields',
    about: 'A label, the control, help and an error, laid out the same everywhere.',
    demos: [
      {
        title: 'Help, error and required',
        render: () => (
          <div class="pg-stack">
            <Field label="Name" for="pg-f1" help="Shown in lists." required>
              <input id="pg-f1" class="sp-input" value="build-01" />
            </Field>
            <Field label="Address" for="pg-f2" error="That is not an address.">
              <input id="pg-f2" class="sp-input" value="hub..example" aria-invalid="true" />
            </Field>
          </div>
        ),
      },
      {
        title: 'Inline, for a switch',
        render: () => (
          <Field label="Start with the host" for="pg-f3" inline>
            <input id="pg-f3" type="checkbox" class="sp-check" checked />
          </Field>
        ),
      },
    ],
  },
  'sparrow.form@1': {
    group: 'Fields',
    about: 'A form from field specs: it validates, shows problems by the fields, and submits the values.',
    demos: [
      {
        title: 'Every kind',
        note: 'Submit with the name empty to see a problem; Enter in a one-line field submits.',
        render: () => {
          const [out, setOut] = createSignal<Record<string, unknown> | undefined>();
          return (
            <div class="pg-stack">
              <Form fields={SAMPLE_FIELDS} value={{ cpu: 2, size: 'm', autostart: true }} submit="Make it" onSubmit={async (v) => { await new Promise((r) => setTimeout(r, 400)); setOut(v); }} />
              <Show when={out()}>{(v) => <code class="pg-out">{JSON.stringify(v())}</code>}</Show>
            </div>
          );
        },
      },
      {
        title: 'Problems from the server',
        render: () => <Form fields={SAMPLE_FIELDS.slice(0, 2)} value={{ name: 'build-01' }} problems={{ name: 'A machine with that name exists.' }} onSubmit={() => {}} />,
      },
    ],
  },
  'sparrow.dialog@1': {
    group: 'Overlays',
    about: 'A modal with a title, content and buttons. On a phone it is a bottom sheet.',
    demos: (['sm', 'md', 'lg'] as const).map((size) => ({
      title: `Size ${size}`,
      note: size === 'md' ? 'Esc or the backdrop closes it; focus stays inside while it is open.' : undefined,
      render: () => {
        const [open, setOpen] = createSignal(false);
        return (
          <>
            <Button onClick={() => setOpen(true)}>Open {size}</Button>
            <Dialog
              open={open()}
              onClose={() => setOpen(false)}
              size={size}
              title="Rename machine"
              description="The new name shows everywhere the machine is listed."
              footer={
                <>
                  <Button variant="ghost" onClick={() => setOpen(false)}>Cancel</Button>
                  <Button variant="primary" onClick={() => setOpen(false)}>Rename</Button>
                </>
              }
            >
              <Field label="Name" for={`pg-dlg-${size}`}>
                <input id={`pg-dlg-${size}`} class="sp-input" value="build-01" />
              </Field>
            </Dialog>
          </>
        );
      },
    })),
  },
  'sparrow.flow@1': {
    group: 'Overlays',
    about: 'A full-window flow of steps, for making something. Its own screen until it is done or left.',
    demos: [
      {
        title: 'Steps',
        render: () => {
          const steps = [{ id: 'kind', label: 'Kind' }, { id: 'size', label: 'Size' }, { id: 'name', label: 'Name' }];
          const [open, setOpen] = createSignal(false);
          const [at, setAt] = createSignal(0);
          const close = () => {
            setOpen(false);
            setAt(0);
          };
          return (
            <>
              <Button variant="primary" icon="plus" onClick={() => setOpen(true)}>Make a machine</Button>
              <Flow
                open={open()}
                onClose={close}
                title="Make a machine"
                steps={steps}
                step={steps[at()]!.id}
                heading={['How should it run?', 'How big?', 'What is it called?'][at()]}
                onBack={at() > 0 ? () => setAt(at() - 1) : undefined}
                footer={<Button variant="primary" onClick={() => (at() < 2 ? setAt(at() + 1) : close())}>{at() < 2 ? 'Next' : 'Make it'}</Button>}
              >
                <Callout>Step {at() + 1} of 3.</Callout>
              </Flow>
            </>
          );
        },
      },
    ],
  },
  'sparrow.confirm@1': {
    group: 'Overlays',
    about: 'Asks before something that cannot be undone. Modules call ui.confirm(); the part is how it looks.',
    demos: [
      {
        title: 'Danger',
        render: () => {
          const [open, setOpen] = createSignal(false);
          return (
            <>
              <Button variant="danger" onClick={() => setOpen(true)}>Delete machine</Button>
              <Show when={open()}>
                <Confirm title="Delete build-01?" body="Its disks go too. This cannot be undone." confirm="Delete" danger onResult={(ok) => { setOpen(false); ui.toast({ title: ok ? 'Deleted' : 'Kept' }); }} />
              </Show>
            </>
          );
        },
      },
      { title: 'Through ui.confirm()', render: () => <Button onClick={() => void ui.confirm({ title: 'Restart the hub?', body: 'Sessions reconnect by themselves.' }).then((ok) => ui.toast({ title: ok ? 'Restarting' : 'Not restarted' }))}>Restart</Button> },
    ],
  },
  'sparrow.prompt@1': {
    group: 'Overlays',
    about: 'Asks for one value with a field. Modules call ui.prompt(); the part is how it looks.',
    demos: [
      {
        title: 'Text',
        render: () => {
          const [open, setOpen] = createSignal(false);
          return (
            <>
              <Button onClick={() => setOpen(true)}>Rename</Button>
              <Show when={open()}>
                <Prompt title="Rename machine" field={{ key: 'name', kind: 'text', required: true }} value="build-01" confirm="Rename" onResult={(v) => { setOpen(false); if (v !== undefined) ui.toast({ title: `Renamed to ${String(v)}` }); }} />
              </Show>
            </>
          );
        },
      },
    ],
  },
  'sparrow.toasts@1': {
    group: 'Overlays',
    about: 'Short notices in a corner that go by themselves. Modules call ui.toast(); the part is how they look.',
    demos: [
      { title: 'Through ui.toast()', render: () => row(...TONES.map((t) => <Button size="sm" onClick={() => ui.toast({ title: `A ${t} notice`, tone: t, description: 'It goes after five seconds.' })}>{t}</Button>), <Button size="sm" onClick={() => ui.toast({ title: 'Machine deleted', action: { label: 'Undo', run: say('Undone') } })}>With an action</Button>) },
      {
        title: 'Drawn in place',
        render: () => {
          const items: Toast[] = [{ id: 1, title: 'Saved', tone: 'ok' }, { id: 2, title: 'Could not reach the nest', tone: 'danger', description: 'Retrying in 10s.' }];
          return (
            <div class="pg-toasts">
              <Toasts items={items} dismiss={() => {}} />
            </div>
          );
        },
      },
    ],
  },
  'sparrow.tooltip@1': {
    group: 'Basics',
    about: 'A short hint on hover or focus. Plain text only: it cannot be focused. Icon buttons get one from their label.',
    demos: [
      {
        title: 'On any trigger',
        note: 'Rest the pointer or tab to a button. On a touch screen tooltips stay away; the label is still the name.',
        render: () =>
          row(
            <Tooltip content="Saves without closing">{(t) => <button {...t} type="button" class="sp-btn">Save</button>}</Tooltip>,
            <Tooltip content="Search" shortcut="mod+k" type="label">{(t) => <button {...t} type="button" class="sp-icon-btn" aria-label="Search"><Icon name="search" /></button>}</Tooltip>,
            <IconButton icon="refresh" label="Refresh" shortcut="mod+r" />,
          ),
      },
    ],
  },
  'sparrow.info-tip@1': {
    group: 'Basics',
    about: 'An info button whose tip opens on hover, focus or a press, so a touch screen can read it too.',
    demos: [{ title: 'Next to a label', render: () => row(<span>Retention</span>, <InfoTip>Events older than this are deleted at midnight, hub time.</InfoTip>) }],
  },
  'sparrow.avatar@1': {
    group: 'Basics',
    about: 'A person or a thing: a picture, or initials in a colour picked from the name.',
    demos: [
      { title: 'Sizes', render: () => row(...(['xs', 'sm', 'md', 'lg'] as const).map((s) => <Avatar name="Ada Lovelace" size={s} />)) },
      { title: 'Names pick the colour', render: () => row(...['Ada Lovelace', 'Grace Hopper', 'Alan Turing', 'Katherine Johnson', 'Linus', 'build-bot'].map((n) => <Avatar name={n} />), <Avatar name="Deploy agent" kind="thing" />) },
      { title: 'A picture that fails', note: 'The initials stay when the image does not load.', render: () => row(<Avatar name="Grace Hopper" src="/nowhere.png" size="lg" />) },
    ],
  },
  'sparrow.avatar-stack@1': {
    group: 'Basics',
    about: 'A few people, overlapping, then +N.',
    demos: [{ title: 'Over the limit', render: () => row(<AvatarStack people={['Ada Lovelace', 'Grace Hopper', 'Alan Turing', 'Katherine Johnson', 'Linus Torvalds', 'Barbara Liskov'].map((name) => ({ name }))} />, <AvatarStack size="md" people={[{ name: 'Ada Lovelace' }, { name: 'Grace Hopper' }]} />) }],
  },
  'sparrow.identicon@1': {
    group: 'Basics',
    about: 'A small image unique to an id, for things with no picture or icon of their own.',
    demos: [{ title: 'Seeds', render: () => row(...['m1', 'm2', 'db-primary', 'staging-web', 'gpu-lab', 'build-01'].map((s) => <Identicon seed={s} size="md" />), <Identicon seed="m1" />) }],
  },
  'sparrow.count@1': {
    group: 'Basics',
    about: 'A number in a pill: unread, failing, waiting.',
    demos: [{ title: 'Tones and the cap', render: () => row(<Count value={3} />, <Count value={12} tone="info" />, <Count value={2} tone="danger" />, <Count value={140} />, <Count value={7} tone="ok" />) }],
  },
  'sparrow.chip@1': {
    group: 'Basics',
    about: 'A tag or a choice, with a hue and a remove button if it can go.',
    demos: [
      {
        title: 'Removable',
        note: 'Each remove button is named after its chip (Remove linux).',
        render: () => {
          const [tags, setTags] = createSignal(['ci', 'linux', 'gpu', 'nightly']);
          return row(...[<For each={tags()}>{(t) => <Chip hue={hueOfTag(t)} onRemove={() => setTags(tags().filter((x) => x !== t))}>{t}</Chip>}</For>]);
        },
      },
      { title: 'Plain and with an icon', render: () => row(<Chip>draft</Chip>, <Chip icon="folder">Website</Chip>, <Chip hue="orchid" disabled>locked</Chip>) },
    ],
  },
  'sparrow.status-dot@1': {
    group: 'Basics',
    about: 'A dot for a status, with a name when no text says it. State is the dot with its text.',
    demos: [{ title: 'Tones', render: () => row(...TONES.map((t) => <StatusDot tone={t} label={t} />), <StatusDot tone="info" pulse label="live" />) }],
  },
  'sparrow.kbd@1': {
    group: 'Basics',
    about: 'A key or a shortcut, drawn for this platform: ⌘K on a Mac, Ctrl+K elsewhere.',
    demos: [{ title: 'Shortcuts', render: () => row(<Kbd keys="mod+k" />, <Kbd keys="shift+?" />, <Kbd keys="mod+shift+p" />, <Kbd>Esc</Kbd>) }],
  },
  'sparrow.truncate@1': {
    group: 'Basics',
    about: 'Text cut to fit with an ellipsis, the whole of it in the title. Middle truncation keeps the end of ids.',
    demos: [
      {
        title: 'End, middle and lines',
        render: () => (
          <div class="pg-stack" style={{ 'max-width': '280px' }}>
            <Truncate text="A very long machine name that does not fit in a narrow column" />
            <Truncate text="sha256:3f9a7c0e5b1d2a4c6e8f0a1b3c5d7e9f1a2b4c6d8e0f2a4b6c8d0e2f4a6c1d2" middle mono />
            <Truncate lines={2} text="Wrapped text cut after two lines keeps a paragraph to a fixed height in a card or a row, and the rest is in the title." />
          </div>
        ),
      },
    ],
  },
  'sparrow.skeleton@1': {
    group: 'Basics',
    about: 'The shape of what is loading, so the page does not jump when it arrives.',
    demos: [{ title: 'Shapes', render: () => <div class="pg-row" style={{ 'align-items': 'flex-start' }}><Skeleton shape="circle" width="36px" /><div style={{ flex: '1' }}><Skeleton lines={3} /></div><Skeleton shape="block" width="120px" height="64px" /></div> }],
  },
  'sparrow.spinner@1': {
    group: 'Basics',
    about: 'Something is under way and how long is unknown. Read out by its label.',
    demos: [{ title: 'Sizes', render: () => row(<Spinner size="sm" />, <Spinner />, <Spinner size="lg" label="Connecting" />) }],
  },
  'sparrow.progress@1': {
    group: 'Basics',
    about: 'How far something has got, or a moving bar while that is unknown.',
    demos: [
      {
        title: 'Known and unknown',
        render: () => (
          <div class="pg-stack">
            <Progress value={42} label="Uploading image" showValue />
            <Progress value={100} label="Done" tone="ok" showValue />
            <Progress value={88} label="Disk" tone="warn" showValue />
            <Progress value={null} label="Waiting for the nest" />
          </div>
        ),
      },
    ],
  },
  'sparrow.field.text@1': controlPage('text'),
  'sparrow.field.longtext@1': controlPage('longtext'),
  'sparrow.field.number@1': controlPage('number'),
  'sparrow.field.boolean@1': controlPage('boolean'),
  'sparrow.field.enum@1': controlPage('enum'),
  'sparrow.field.secret@1': controlPage('secret'),
  'sparrow.field.date@1': controlPage('date'),
  'sparrow.field.datetime@1': controlPage('datetime'),
  'sparrow.field.bytes@1': controlPage('bytes'),
  'sparrow.field.tags@1': controlPage('tags'),
  'sparrow.field.json@1': controlPage('json'),
};
