import { useEffect, useState } from "react";
import { listGroupNames } from "../services/contactGroups";

export function useGroupDirectory(profileId: string, locked: boolean) {
  const [contactGroupNames, setContactGroupNames] = useState<string[]>([]);
  const [groupFilter, setGroupFilter] = useState<string | null>(null);
  const [groupLoadFailed, setGroupLoadFailed] = useState(false);
  const [owner, setOwner] = useState(profileId);
  if (owner !== profileId) {
    setOwner(profileId);
    setContactGroupNames([]);
    setGroupFilter(null);
    setGroupLoadFailed(false);
  }
  useEffect(() => {
    if (locked || !profileId) return;
    let current = true;
    void listGroupNames(profileId).then(
      (names) => {
        if (current) {
          setContactGroupNames(names);
          setGroupLoadFailed(false);
        }
      },
      () => {
        if (current) setGroupLoadFailed(true);
      },
    );
    return () => {
      current = false;
    };
  }, [profileId, locked]);
  return {
    contactGroupNames,
    setContactGroupNames,
    groupFilter,
    setGroupFilter,
    groupLoadFailed,
  };
}
