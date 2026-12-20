import { useMemo } from "react";
import {
  folderTree,
  type CloudFolder,
  type FolderNode,
} from "../../state/cloudFolders";

export function useAccountFolders(folders?: CloudFolder[]) {
  return useMemo(() => {
    const groups = new Map<string, FolderNode[]>();
    for (const node of folderTree(folders ?? [])) {
      const id = node.folder.accountId;
      const roots = groups.get(id);
      if (roots) roots.push(node);
      else groups.set(id, [node]);
    }
    return groups;
  }, [folders]);
}
