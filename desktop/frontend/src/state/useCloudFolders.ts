import { useCallback, useEffect, useRef, useState } from "react";
import * as MailService from "../../bindings/omnimail/services/mailservice";
import type { EmailAccount } from "../types/account";
import { isCloudId, type CloudFolder } from "./cloudFolders";
import { useProfileGuard } from "./useProfileGuard";
import { isWailsDesktop } from "./storageHelpers";

const emptyRows: CloudFolder[] = [];
interface Catalog {
  profile: string;
  rows: CloudFolder[];
  failed?: boolean;
}

export function useCloudFolders(profile: string, accounts: EmailAccount[]) {
  const [catalog, setCatalog] = useState<Catalog>({ profile: "", rows: [] });
  const isCurrentProfile = useProfileGuard(profile);
  const version = useRef(0);
  const [retry, setRetry] = useState(0);
  const key = accounts
    .map((a) => [a.id, a.status, a.lastSyncedAt].join(":"))
    .join("|");
  const desktop = isWailsDesktop();
  useEffect(() => {
    if (!desktop || !key) return;
    const current = ++version.current;
    let disposed = false;
    void MailService.ListIMAPFolders()
      .then((rows) => {
        if (!disposed && current === version.current)
          setCatalog({
            profile,
            rows: (rows ?? []).filter((f): f is CloudFolder => isCloudId(f.id)),
          });
      })
      .catch(() => {
        if (!disposed && current === version.current)
          setCatalog((prev) => ({
            profile,
            rows: prev.profile === profile ? prev.rows : [],
            failed: true,
          }));
      });
    return () => {
      disposed = true;
    };
  }, [desktop, key, profile, retry]);
  const folders = catalog.profile === profile ? catalog.rows : emptyRows;
  const createFolder = useCallback(
    async (
      accountId: string,
      parentId: string,
      name: string,
      localOnly = false,
    ) => {
      const parent = folders.find((f) => f.id === parentId);
      const row = desktop
        ? localOnly
          ? await MailService.CreateLocalMailFolder(accountId, parentId, name)
          : await MailService.CreateIMAPFolder(accountId, parentId, name)
        : {
            accountId,
            id: "imap:" + crypto.randomUUID(),
            path: parent ? parent.path + parent.delimiter + name : name,
            delimiter: "/",
            present: !localOnly,
            localOnly,
            selectable: true,
            canCreate: true,
          };
      if (!isCurrentProfile()) return;
      if (!isCloudId(row.id) || row.accountId !== accountId)
        throw new Error("Invalid folder");
      const saved: CloudFolder = { ...row, id: row.id };
      version.current++;
      setCatalog((prev) => {
        const before = prev.profile === profile ? prev.rows : [];
        return {
          profile,
          rows: [...before.filter((f) => f.id !== saved.id), saved].sort(
            (a, b) => a.path.localeCompare(b.path),
          ),
        };
      });
      if (desktop) setRetry((n) => n + 1);
      return saved;
    },
    [desktop, folders, profile, isCurrentProfile],
  );
  async function manageFolder(
    folder: CloudFolder,
    name: string,
    remove: boolean,
  ) {
    if (desktop) {
      if (folder.localOnly)
        await MailService.ManageLocalMailFolder(
          folder.accountId,
          folder.id,
          name,
          remove,
        );
      else if (remove)
        await MailService.DeleteEmptyIMAPFolder(folder.accountId, folder.id);
      else
        await MailService.RenameIMAPFolder(folder.accountId, folder.id, name);
      if (!isCurrentProfile()) return;
      version.current++;
      setRetry((n) => n + 1);
      return;
    }
    const prefix = folder.delimiter
      ? folder.path.slice(0, folder.path.lastIndexOf(folder.delimiter) + 1)
      : "";
    setCatalog((prev) => {
      const rows = prev.rows
        .filter((f) => !remove || f.id !== folder.id)
        .map((f) => {
          const child =
            folder.delimiter &&
            f.localOnly === folder.localOnly &&
            f.path.startsWith(folder.path + folder.delimiter);
          if (
            f.accountId !== folder.accountId ||
            (!child && f.id !== folder.id)
          )
            return f;
          return {
            ...f,
            path: prefix + name + f.path.slice(folder.path.length),
          };
        });
      return { ...prev, rows };
    });
  }
  return {
    manageFolder,
    folders,
    createFolder,
    foldersFailed: catalog.profile === profile && catalog.failed,
    foldersLoading: desktop && Boolean(key) && catalog.profile !== profile,
    reloadFolders: () => setRetry((n) => n + 1),
  };
}
