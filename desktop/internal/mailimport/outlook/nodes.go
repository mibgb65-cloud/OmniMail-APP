package outlook

import (
	"context"
	"errors"
	"strings"
	"time"

	pst "github.com/msilvoso/go-pst/v6/pkg"
)

// 属性表按行读取，避免损坏的一封邮件终止整箱迭代。ANSI 文件的目录名为 String8。
func subfolders(parent pst.Folder) ([]pst.Folder, error) {
	if !parent.HasSubFolders {
		return nil, nil
	}
	if parent.File.FormatType != pst.FormatTypeANSI {
		return parent.GetSubFolders()
	}
	table, err := parent.GetSubFoldersTableContext()
	if err != nil {
		return nil, err
	}
	children := make([]pst.Folder, 0, len(table.Properties))
	for _, row := range table.Properties {
		child := pst.Folder{File: parent.File}
		for _, p := range row {
			r, err := table.GetPropertyReader(p)
			if err != nil {
				return nil, err
			}
			switch p.ID {
			case 0x3001:
				child.Name, err = decodeString(&r, 1252, 4096)
			case 0x67f2:
				var id int32
				id, err = r.GetInteger32()
				child.Identifier = pst.Identifier(uint32(id))
			case 0x3602:
				child.MessageCount, err = r.GetInteger32()
			case 0x360a:
				child.HasSubFolders, err = r.GetBoolean()
			}
			if err != nil {
				return nil, err
			}
		}
		children = append(children, child)
	}
	return children, nil
}

func openNode(file *pst.File, id pst.Identifier) (*pst.Message, error) {
	node, err := file.GetNodeBTreeNode(id)
	if err != nil {
		return nil, err
	}
	data, err := file.GetBlockBTreeNode(node.DataIdentifier)
	if err != nil {
		return nil, err
	}
	heap, err := file.GetHeapOnNode(data)
	if err != nil {
		return nil, err
	}
	local, err := file.GetLocalDescriptors(node)
	if err != nil {
		return nil, err
	}
	props, err := file.GetPropertyContext(heap)
	if err != nil {
		return nil, err
	}
	return &pst.Message{Identifier: id, File: file, PropertyContext: props, LocalDescriptors: local}, nil
}

func (a *archive) messages(folder pst.Folder, path string) error {
	table, err := folder.GetMessageTableContext()
	if err != nil {
		return a.visit(Item{Path: path, Err: errors.New("无法读取 PST 邮件列表")})
	}
	for i := range table.Properties {
		if err := a.ctx.Err(); err != nil {
			return err
		}
		item := Item{Path: path, Index: i + 1}
		item.Err = a.decode(&table, i, &item)
		if err := a.visit(item); err != nil {
			return err
		}
	}
	return nil
}

func (a *archive) decode(table *pst.TableContext, i int, item *Item) (err error) {
	defer func() {
		if recover() != nil {
			err = errDamaged
		}
	}()
	if len(table.Properties[i]) != 1 {
		return errDamaged
	}
	r, err := table.GetPropertyReader(table.Properties[i][0])
	if err != nil {
		return errDamaged
	}
	v, err := r.GetInteger32()
	if err != nil {
		return errDamaged
	}
	id := pst.Identifier(uint32(v))
	if id.GetType() != pst.IdentifierTypeNormalMessage {
		item.Skip = true
		return nil
	}
	msg, err := openNode(r.File, id)
	if err != nil {
		return errDamaged
	}
	remaining := 4096
	props := fields{msg: msg, left: a.maxBytes, attachmentsLeft: &remaining}
	return props.decodeMessage(a.ctx, item)
}

func (props *fields) decodeMessage(ctx context.Context, item *Item) error {
	maxBytes := props.left
	props.codepage = int(props.number(0x3ffd))
	class := strings.ToLower(props.text(0x001a))
	if class != "" && !strings.HasPrefix(class, "ipm.note") && !strings.HasPrefix(class, "report.ipm.note.") {
		item.Skip = true
		return nil
	}
	flags := props.number(0x0e07)
	item.Read = flags&1 != 0
	item.Received = props.date(0x0e06)
	if item.Received.IsZero() {
		item.Received = props.date(0x0039)
	}
	if item.Received.IsZero() {
		item.Received = props.date(0x3007)
	}
	return props.build(ctx, item, flags&0x10 != 0, maxBytes)
}

func (p *fields) date(id uint16) time.Time {
	if r, err := p.reader(id); err == nil {
		if ns, err := r.GetDate(); err == nil && ns > 0 {
			return time.Unix(0, ns).UTC()
		}
	}
	return time.Time{}
}
