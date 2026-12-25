package enterprise

import (
	"encoding/xml"
	"io"
	"slices"
	"strings"
)

type vendorDept struct {
	name   string
	parent string
}

type vendorEntry struct {
	member Member
	depts  []string
}

// 263 邮箱返回的目录以 info 的 closed 节点表示部门、child 节点表示成员。
func (c *collector) vendorXML(value string) error {
	dec := xml.NewDecoder(strings.NewReader(value))
	dec.CharsetReader = xmlCharset
	depts := map[string]vendorDept{}
	var rows []map[string]string
	root, depth := false, 0
	for {
		token, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return ErrFormat
		}
		switch t := token.(type) {
		case xml.StartElement:
			if depth == 0 {
				if root || strings.ToLower(t.Name.Local) != "address" {
					return ErrFormat
				}
				root = true
			}
			depth++
			if depth > 32 || len(t.Attr) > 32 {
				return ErrLimit
			}
			if strings.ToLower(t.Name.Local) != "info" {
				continue
			}
			fields := make(map[string]string, len(t.Attr))
			for _, a := range t.Attr {
				key := strings.ToLower(a.Name.Local)
				if _, exists := fields[key]; exists {
					return ErrFormat
				}
				fields[key] = strings.TrimSpace(a.Value)
			}
			switch fields["type"] {
			case "closed":
				id := fields["id"]
				name, ok := clean(fields["name"], 128)
				if id == "" || !ok || name == "" {
					return ErrFormat
				}
				if _, exists := depts[id]; exists {
					return ErrFormat
				}
				if len(depts) >= MaxMembers {
					return ErrLimit
				}
				depts[id] = vendorDept{name: name, parent: fields["parent"]}
			case "child":
				if len(rows) >= MaxMembers*4 {
					return ErrLimit
				}
				rows = append(rows, fields)
			}
		case xml.EndElement:
			depth--
		case xml.Directive:
			return ErrFormat
		case xml.CharData:
			if strings.TrimSpace(string(t)) != "" {
				return ErrFormat
			}
		}
	}
	if !root || depth != 0 {
		return ErrFormat
	}
	paths := make(map[string]string, len(depts))
	for id := range depts {
		paths[id] = vendorDeptPath(depts, id)
	}
	return c.addVendorMembers(rows, paths)
}

func vendorDeptPath(depts map[string]vendorDept, id string) string {
	parts := make([]string, 0, 8)
	seen := map[string]bool{}
	for len(parts) < 32 && !seen[id] {
		dept, ok := depts[id]
		if !ok {
			break
		}
		seen[id] = true
		parts = append(parts, dept.name)
		if dept.parent == "" || dept.parent == "0" {
			break
		}
		id = dept.parent
	}
	slices.Reverse(parts)
	return strings.Join(parts, " / ")
}

func (c *collector) addVendorMembers(rows []map[string]string, paths map[string]string) error {
	entries := map[string]*vendorEntry{}
	var order []string
	for _, fields := range rows {
		path, ok := paths[fields["parent"]]
		if !ok {
			continue // 我的通讯录与邮件组等非企业部门节点不导入
		}
		email := fields["displayemail"]
		if email == "" {
			email = fields["id"]
		}
		key := strings.ToLower(email)
		entry := entries[key]
		if entry == nil {
			entry = &vendorEntry{member: Member{
				Email: email, Name: fields["name"], Title: fields["job"],
				Mobile: fields["mobile"], Phone: fields["tel"], Fax: fields["fax"],
			}}
			entries[key] = entry
			order = append(order, key)
		}
		if !slices.Contains(entry.depts, path) {
			if len(entry.depts) >= 256 {
				return ErrLimit
			}
			entry.depts = append(entry.depts, path)
		}
	}
	if len(order) == 0 {
		return ErrFormat
	}
	for _, key := range order {
		entry := entries[key]
		entry.member.Department = strings.Join(entry.depts, " · ")
		if err := c.add(entry.member); err != nil {
			return err
		}
	}
	if c.Skipped > 0 || c.Duplicates > 0 {
		return ErrFormat
	}
	return nil
}
