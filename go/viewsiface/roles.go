package viewsiface

import (
	"slices"
	"strings"

	"github.com/aiviarium/sparrow/go/schema"
)

// Role is what part a field plays in the struct it is a field of
// (sparrow.views.descriptions.roles), as `sparrow.role` writes it.
type Role string

// The roles derived views read; the others are only named in roleNames.
const (
	RoleID      Role = "id"
	RoleTitle   Role = "title"
	RoleBody    Role = "body"
	RoleCreated Role = "created"
	RoleTime    Role = "time"
	RoleParent  Role = "parent"
	RoleFacet   Role = "facet"
)

// AllRoles are all the roles.
var AllRoles = []Role{RoleID, RoleTitle, "subtitle", "summary", RoleBody, "media_type", "status", "progress", RoleCreated, "updated", RoleTime,
	"person", "image", "url", "tag", RoleParent, RoleFacet, "file_path", "file_revision"}

// roleNames is the table of the roles a field takes by its name in words,
// without case, where it has none of its own.
var roleNames = map[string]Role{
	"id":   RoleID,
	"name": RoleTitle, "title": RoleTitle, "display name": RoleTitle, "label": RoleTitle,
	"summary": "summary", "description": "summary", "preview": "summary",
	"body": RoleBody, "content": RoleBody, "text": RoleBody,
	"media type": "media_type", "content type": "media_type", "mime type": "media_type",
	"status": "status", "state": "status", "phase": "status",
	"progress": "progress",
	"created":  RoleCreated, "created at": RoleCreated,
	"updated": "updated", "updated at": "updated", "modified at": "updated", "last seen at": "updated",
	"author": "person", "owner": "person", "created by": "person", "by": "person",
	"image": "image", "avatar": "image", "picture": "image", "thumbnail": "image",
	"url": "url", "href": "url", "link": "url", "web url": "url",
	"tags": "tag", "labels": "tag",
	"parent": RoleParent, "parent id": RoleParent,
	"facet": RoleFacet,
}

// roleKinds is what each role that can't be played by every type can be
// played by (sparrow.views.descriptions.roles.role_types); a role not named
// here is played by any.
var roleKinds = func() map[Role][]string {
	m := map[Role][]string{
		RoleID: {"string", "integer", "uuid"}, RoleParent: {"string", "integer", "uuid"},
		RoleCreated: {"timestamp"}, "updated": {"timestamp"}, RoleTime: {"timestamp"},
		"progress": {"integer", "float"},
		"tag":      {"string", "enum", "list:string", "list:enum"},
	}
	for _, r := range []Role{RoleTitle, "subtitle", "summary", RoleBody, "media_type", "url", RoleFacet, "file_path", "file_revision"} {
		m[r] = []string{"string"}
	}
	return m
}()

// kindOf says what a type holds for the roles, through optionals and aliases:
// string, integer, float, uuid, timestamp, enum, or list:K of one of those;
// or "".
func kindOf(types map[uint64]*schema.TypeDef, t schema.TypeRef) string {
	for i := 0; i < 64; i++ {
		switch {
		case t.Kind == schema.RefOptional:
			t = *t.Elem
			continue
		case t.Kind == schema.RefList:
			if k := kindOf(types, *t.Elem); k != "" && !strings.HasPrefix(k, "list:") {
				return "list:" + k
			}
			return ""
		case t.Kind != schema.RefNamed:
			return ""
		}
		td := types[t.ID]
		switch {
		case td == nil:
			return map[uint64]string{
				schema.TypeString: "string", schema.TypeInt: "integer", schema.TypeUint: "integer", schema.TypeFloat32: "float",
				schema.TypeFloat64: "float", schema.TypeUUID: "uuid", schema.TypeTimestamp: "timestamp",
			}[t.ID]
		case td.Kind == schema.KindAlias:
			t = td.Target
		case td.Kind == schema.KindEnum:
			return "enum"
		default:
			return ""
		}
	}
	return ""
}

func canPlay(types map[uint64]*schema.TypeDef, r Role, t schema.TypeRef) bool {
	return PlayedBy(r, kindOf(types, t))
}

// PlayedBy reports whether a value of a kind, one of string, integer, float,
// uuid, timestamp, enum, or list:K of one of those, can play a role
// (sparrow.views.descriptions.roles.role_types).
func PlayedBy(r Role, kind string) bool {
	kinds, restricted := roleKinds[r]
	return !restricted || slices.Contains(kinds, kind)
}

// annotatedRole is the role a field's `sparrow.role` gives it, else its
// alias's, else "": a role the type can't play counts as none
// (sparrow.views.descriptions.roles.role_types).
func annotatedRole(types map[uint64]*schema.TypeDef, f *schema.Field) Role {
	read := func(ann schema.Annotations) Role {
		r := Role(textOf(ann, AnnotationRole))
		if slices.Contains(AllRoles, r) && canPlay(types, r, f.Type) {
			return r
		}
		return ""
	}
	if r := read(f.Annotations); r != "" {
		return r
	}
	t := f.Type
	for i := 0; i < 64; i++ {
		if t.Kind == schema.RefOptional {
			t = *t.Elem
			continue
		}
		td := types[t.ID]
		if t.Kind != schema.RefNamed || td == nil || td.Kind != schema.KindAlias {
			return ""
		}
		if r := read(td.Annotations); r != "" {
			return r
		}
		t = td.Target
	}
	return ""
}

// Roles is the role of each field of a struct, by its tag, for the fields that
// have one: its `sparrow.role`, else its alias's, else the role the table
// gives its name in words, where no other field of the struct has that role
// already, the first in tag order taking it
// (sparrow.views.descriptions.roles.role and role_by_name).
func Roles(types map[uint64]*schema.TypeDef, t *schema.TypeDef) map[uint64]Role {
	out := map[uint64]Role{}
	had := map[Role]bool{}
	for i := range t.Fields {
		if f := &t.Fields[i]; !f.Removed() {
			if r := annotatedRole(types, f); r != "" {
				out[f.Tag], had[r] = r, true
			}
		}
	}
	for i := range t.Fields {
		f := &t.Fields[i]
		if _, ok := out[f.Tag]; ok || f.Removed() {
			continue
		}
		if r, ok := roleNames[strings.ToLower(NameInWords(f.Name))]; ok && !had[r] && canPlay(types, r, f.Type) {
			out[f.Tag], had[r] = r, true
		}
	}
	return out
}

// Effect is what a method's call does to the things it reaches
// (sparrow.views.descriptions.effects), as `sparrow.effect` writes it.
type Effect string

const (
	EffectRead   Effect = "read"
	EffectCreate Effect = "create"
	EffectUpdate Effect = "update"
	EffectDelete Effect = "delete"
	EffectRun    Effect = "run"
)

// effectWords is the table of the effects a method takes by the first word of
// its name.
var effectWords = map[string]Effect{
	"get": EffectRead, "list": EffectRead, "watch": EffectRead, "read": EffectRead, "search": EffectRead, "find": EffectRead, "show": EffectRead,
	"create": EffectCreate, "add": EffectCreate, "new": EffectCreate, "make": EffectCreate, "post": EffectCreate, "invite": EffectCreate,
	"update": EffectUpdate, "set": EffectUpdate, "edit": EffectUpdate, "rename": EffectUpdate, "move": EffectUpdate, "change": EffectUpdate, "describe": EffectUpdate,
	"delete": EffectDelete, "remove": EffectDelete, "destroy": EffectDelete, "revoke": EffectDelete, "purge": EffectDelete, "drop": EffectDelete,
}

// Effects are all the effects.
var Effects = []Effect{EffectRead, EffectCreate, EffectUpdate, EffectDelete, EffectRun}

// EffectOf is the effect of a method: its `sparrow.effect`, else the one its
// name's first word gives, else run.
func EffectOf(m *schema.Method) Effect {
	if e := Effect(textOf(m.Annotations, AnnotationEffect)); slices.Contains(Effects, e) {
		return e
	}
	first, _, _ := strings.Cut(NameInWords(m.Name), " ")
	if e, ok := effectWords[strings.ToLower(first)]; ok {
		return e
	}
	return EffectRun
}
