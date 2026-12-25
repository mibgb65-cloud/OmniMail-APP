import { useI18n } from "../../i18n";
import { Button } from "../ui/button";
import { Checkbox } from "../common/Checkbox";
import { CustomSelect } from "../common/CustomSelect";
import { Icon } from "../common/Icon";
import { ConditionRow } from "./ConditionRow";
import { leaf, type Scope, type Condition, type Mode, fields } from "./fields";
import { group } from "./normalize";
import "./conditions.css";

type Props = {
  scope: Scope;
  nodes: Condition[];
  mode: string;
  title?: string;
  onChange: (nodes: Condition[], mode: Mode) => void;
  depth?: number;
  negate?: boolean;
  toggle?: (negate: boolean) => void;
  remove?: () => void;
  lockedMode?: boolean;
  exclude?: Condition[];
  onExclude?: (nodes: Condition[]) => void;
  maxDepth?: number;
};

export function ConditionTree({
  nodes,
  mode,
  title,
  scope,
  onChange,
  depth = 0,
  negate,
  toggle,
  remove,
  lockedMode,
  exclude,
  onExclude,
  maxDepth = scope === "inbox" && exclude?.length ? 3 : 4,
}: Props) {
  const { t } = useI18n();
  const first = () =>
    leaf(fields[scope].includes("subject") ? "subject" : fields[scope][0]);
  const set = (items: Condition[]) =>
    onChange(items, mode === "OR" ? "OR" : "AND");
  const addButton = (
    <Button size="sm" variant="ghost" onClick={() => set([...nodes, first()])}>
      <Icon name="plus" size={14} />
      {t("conditionUi.add")}
    </Button>
  );
  const buttons = (
    <div className="condition-add">
      {addButton}
      {depth < maxDepth && (
        <Button
          size="sm"
          variant="ghost"
          onClick={() => set([...nodes, group([first()], "AND")])}
        >
          <Icon name="plus" size={14} />
          {t("conditionUi.addGroup")}
        </Button>
      )}
      {onExclude && !exclude?.length && (
        <Button size="sm" variant="ghost" onClick={() => onExclude([first()])}>
          <Icon name="minus" size={14} />
          {t("conditionUi.addExcept")}
        </Button>
      )}
    </div>
  );
  return (
    <div
      className="condition-tree"
      data-nested={depth > 0}
      data-negated={Boolean(negate)}
    >
      <div className="condition-toolbar">
        {title && <span className="settings-field-title">{title}</span>}
        {nodes.length > 0 && !lockedMode && (
          <CustomSelect
            compact
            ariaLabel={t("conditionUi.join")}
            value={mode}
            onChange={(value) => onChange(nodes, value === "OR" ? "OR" : "AND")}
            options={[
              { value: "AND", label: t("conditionUi.all") },
              { value: "OR", label: t("conditionUi.any") },
            ]}
          />
        )}
        {toggle && (
          <Checkbox
            checked={Boolean(negate)}
            onChange={toggle}
            ariaLabel={t("conditionUi.except")}
          >
            {t("conditionUi.except")}
          </Checkbox>
        )}
        {remove && (
          <Button
            variant="icon"
            className="condition-remove"
            onClick={remove}
            aria-label={t("conditionUi.remove")}
          >
            <Icon name="x" size={14} />
          </Button>
        )}
        {!nodes.length && buttons}
      </div>
      {nodes.map((node, index) => {
        const update = (next: Condition) =>
          set(nodes.map((item, i) => (i === index ? next : item)));
        const drop = () => set(nodes.filter((_, i) => i !== index));
        return node.mode ? (
          <ConditionTree
            key={index}
            depth={depth + 1}
            maxDepth={maxDepth}
            scope={scope}
            nodes={node.children ?? []}
            mode={node.mode}
            negate={node.negate}
            toggle={(negate) => update({ ...node, negate })}
            remove={drop}
            onChange={(children, mode) =>
              children.length ? update({ ...node, children, mode }) : drop()
            }
          />
        ) : (
          <ConditionRow
            key={index}
            scope={scope}
            node={node}
            update={update}
            remove={drop}
          />
        );
      })}
      {nodes.length > 0 && buttons}
      {onExclude && Boolean(exclude?.length) && (
        <ConditionTree
          nodes={exclude ?? []}
          title={t("conditionUi.unless")}
          mode="OR"
          negate
          lockedMode
          scope={scope}
          maxDepth={maxDepth}
          onChange={onExclude}
        />
      )}
    </div>
  );
}
