import { RecipientSuggestions } from "./RecipientSuggestions";
import { Button } from "../ui/button";
import { Input } from "../ui/input";
import { useId, useLayoutEffect, useRef, useState } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import {
  recipientValue,
  type Recipient,
  type RecipientField,
} from "../contacts/enterprise/recipients";
import { useRecipientOptions } from "../contacts/enterprise/useRecipientSuggestions";
import type { GroupSuggestion } from "../contacts/enterprise/localDirectory";
import { supportsDirectory } from "../contacts/enterprise/mailbox";
import { isWailsDesktop } from "../../state/storageHelpers";
import type { ContactItem } from "../../types/workspace";
import { splitRecipientTokens } from "../../utils/recipientList";
import { isValidRecipientToken } from "../../utils/replyTarget";
import { Icon } from "../common/Icon";
import { RecipientChips } from "./RecipientChips";

export function RecipientInputRow({
  field,
  label,
  values,
  contacts,
  onChange,
  trailing,
}: {
  field: RecipientField;
  label: string;
  values: string[];
  contacts: ContactItem[];
  onChange: (next: string[]) => void;
  trailing?: React.ReactNode;
}) {
  const { t, localizeGroup } = useI18n();
  const [text, setText] = useState("");
  const { workspace, composeStore } = useApp();
  const draft = composeStore.draft;
  const enterprise =
    draft &&
    isWailsDesktop() &&
    workspace.accounts?.some(
      (a) => a.id === draft.accountId && supportsDirectory(a),
    );
  const openDirectory = () => {
    if (draft)
      workspace.setOverlay({
        type: "enterprise-directory",
        draftId: draft.id,
        field,
      });
  };
  const query = text.trim().toLowerCase();
  const recipients = useRef<HTMLDivElement>(null);

  const previousLength = useRef(values.length);
  useLayoutEffect(() => {
    const list = recipients.current;
    if (list && values.length > previousLength.current) {
      list.scrollTop = list.scrollHeight;
    }
    previousLength.current = values.length;
  }, [values.length]);

  const used = draft ? [...draft.to, ...draft.cc, ...draft.bcc] : values;
  const { people, suggestions } = useRecipientOptions(
    workspace.activeProfileId,
    enterprise ? draft.accountId : "",
    query,
    contacts,
    used,
    workspace.blacklist,
    localizeGroup,
  );
  const menuId = useId();
  const [highlight, setHighlight] = useState(-1);
  const active = highlight < suggestions.length ? highlight : -1;
  const picker = t("enterprise.picker", { field: label });

  const select = (item: Recipient | GroupSuggestion) => {
    const selected = "group" in item ? item.members : [item];
    onChange([...values, ...selected.map(recipientValue)]);
    setHighlight(-1);
    setText("");
  };
  const commitValue = (val: string) => {
    const tokens = splitRecipientTokens(val);
    if (tokens.length === 0) return;
    const next = [...values];
    for (const tk of tokens) {
      if (!next.includes(tk)) next.push(tk);
    }
    if (next.length !== values.length) onChange(next);
    setHighlight(-1);
    setText("");
  };

  return (
    <div
      className="compose-row compose-row-recipients"
      style={{ position: "relative" }}
    >
      {draft ? (
        <Button
          variant="plain"
          className="compose-row-label ed-open"
          title={picker}
          onClick={openDirectory}
        >
          {label}
        </Button>
      ) : (
        <span className="compose-row-label">{label}</span>
      )}
      <div className="recipient-chips" ref={recipients}>
        <RecipientChips values={values} onChange={onChange} />
        <Input
          variant="plain"
          type="text"
          value={text}
          role="combobox"
          aria-label={label}
          aria-expanded={suggestions.length > 0}
          aria-autocomplete="list"
          aria-controls={suggestions.length ? menuId : undefined}
          aria-activedescendant={
            active >= 0 ? menuId + "-" + active : undefined
          }
          onChange={(e) => {
            setText(e.target.value);
            setHighlight(-1);
          }}
          onPaste={(e) => {
            const pasted = e.clipboardData.getData("text");
            if (splitRecipientTokens(pasted).length > 1) {
              e.preventDefault();
              commitValue([text, pasted].filter(Boolean).join(", "));
            }
          }}
          onKeyDown={(e) => {
            if (e.nativeEvent.isComposing) return;
            if (
              suggestions.length &&
              (e.key === "ArrowDown" || e.key === "ArrowUp")
            ) {
              e.preventDefault();
              const last = suggestions.length - 1;
              if (e.key === "ArrowDown")
                setHighlight(active === last ? 0 : active + 1);
              else setHighlight(active <= 0 ? last : active - 1);
            } else if (
              suggestions.length &&
              e.key === "Enter" &&
              (active >= 0 || !isValidRecipientToken(text))
            ) {
              e.preventDefault();
              if (active >= 0) select(suggestions[active]);
              else if (people.length) select(people[0]);
              else setHighlight(0);
            } else if (e.key === "Enter" || e.key === ",") {
              e.preventDefault();
              commitValue(text);
            } else if (e.key === "Backspace" && !text && values.length > 0) {
              onChange(values.slice(0, -1));
            }
          }}
          onBlur={() => {
            if (text.trim()) commitValue(text);
          }}
          placeholder={t("compose.recipientPlaceholder")}
          className="recipient-query"
        />
      </div>
      {draft && (
        <Button
          variant="icon"
          aria-label={picker}
          title={picker}
          onClick={openDirectory}
        >
          <Icon name="users" size={15} />
        </Button>
      )}
      {trailing}

      {suggestions.length > 0 && (
        <RecipientSuggestions
          anchor={recipients}
          id={menuId}
          items={suggestions}
          index={active}
          select={select}
        />
      )}
    </div>
  );
}
