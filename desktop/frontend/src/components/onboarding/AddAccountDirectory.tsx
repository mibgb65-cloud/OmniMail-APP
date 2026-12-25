import { Button } from "../ui/button";
import { Input } from "../ui/input";
import { useI18n } from "../../i18n";
import type { ProviderCatalogItem, ProviderId } from "../../types/account";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";
import { FadeScroll } from "../common/scroll-fade/FadeScroll";
import {
  CustomBalanceCard,
  EnterpriseExtraBanners,
  ProviderOptionCard,
} from "./AddAccountCards";
import type {
  FilteredPickerDirectory,
  PickerCategoryFilter,
} from "./addAccountCatalog";

export interface AddAccountDirectoryProps {
  activeCategory: PickerCategoryFilter;
  searchQuery: string;
  directory: FilteredPickerDirectory;
  onSearchChange: (next: string) => void;
  onSelectProvider: (item: ProviderCatalogItem) => void;
  onSelectOAuthProvider: (provider: ProviderId) => void;
  onOpenManualImap: () => void;
  onClose: () => void;
}

export function AddAccountDirectory({
  activeCategory,
  searchQuery,
  directory,
  onSearchChange,
  onSelectProvider,
  onSelectOAuthProvider,
  onOpenManualImap,
  onClose,
}: AddAccountDirectoryProps) {
  const { t } = useI18n();

  const showAll = activeCategory === "all";
  const showGroups =
    !directory.hasQuery && (showAll || activeCategory === "enterprise");
  const categories = {
    all: t("onboarding.pickerCatAll"),
    agent: t("onboarding.pickerCatAgent"),
    standard: t("onboarding.pickerCatStandard"),
    enterprise: t("onboarding.pickerCatEnterprise"),
  };
  const categoryLabel = categories[activeCategory];
  const renderGrid = (items: ProviderCatalogItem[], showManual: boolean) => (
    <div className="aam-grid">
      {items.map((item) => (
        <ProviderOptionCard
          key={item.id}
          item={item}
          onSelect={onSelectProvider}
        />
      ))}
      {showManual && <CustomBalanceCard onClick={onOpenManualImap} />}
    </div>
  );

  const renderGroup = (
    title: string,
    hint: string,
    items: ProviderCatalogItem[],
    showManual = false,
  ) => (
    <div className="aam-section-block">
      <div className="aam-section-head">
        <div className="aam-section-title-row">
          <strong className="aam-section-title">{title}</strong>
          <span className="aam-section-badge">{items.length}</span>
        </div>
        <span className="aam-section-hint">{hint}</span>
      </div>
      {renderGrid(items, showManual)}
    </div>
  );

  return (
    <section className="aam-directory">
      <div className="aam-toolbar">
        <div className="aam-search-box">
          <Icon name="search" size={14} className="aam-search-icon" />
          <Input
            variant="plain"
            type="text"
            className="aam-search-input"
            value={searchQuery}
            onChange={(e) => onSearchChange(e.target.value)}
            placeholder={t("onboarding.pickerSearchPlaceholder")}
            aria-label={t("onboarding.pickerSearchAria")}
          />
          {searchQuery && (
            <Button
              variant="icon"
              className="aam-search-clear"
              aria-label={t("onboarding.pickerClearSearchAria")}
              onClick={() => onSearchChange("")}
            >
              <Icon name="x" size={13} />
            </Button>
          )}
        </div>

        <div className="aam-toolbar-actions">
          <span className="aam-summary-count">
            {t("onboarding.pickerSummaryCount", {
              category: categoryLabel,
              count: directory.matched.length,
            })}
          </span>
          <Tooltip label={t("common.closeModal")} shortcut="Esc">
            <Button
              variant="icon"
              onClick={onClose}
              aria-label={t("common.closeModal")}
            >
              <Icon name="x" size={15} />
            </Button>
          </Tooltip>
        </div>
      </div>

      <FadeScroll
        key={`${activeCategory}:${directory.hasQuery ? "q" : "all"}`}
        className="aam-scroll"
        label={categoryLabel}
      >
        {directory.matched.length === 0 ? (
          <div className="aam-empty-state">
            <span className="aam-empty-icon" aria-hidden="true">
              <Icon name="search" size={18} />
            </span>
            <strong className="aam-empty-title">
              {t("onboarding.pickerEmptyTitle")}
            </strong>
            <p className="aam-empty-desc">{t("onboarding.pickerEmptyDesc")}</p>
            <div className="aam-empty-actions">
              {directory.hasQuery && (
                <Button
                  variant="secondary"
                  size="sm"
                  onClick={() => onSearchChange("")}
                >
                  {t("onboarding.pickerClearSearchBtn")}
                </Button>
              )}
              <Button variant="ghost" size="sm" onClick={onOpenManualImap}>
                <Icon name="server" size={13} />
                <span>{t("onboarding.pickerManualBtn")}</span>
              </Button>
            </div>
          </div>
        ) : showGroups ? (
          <div className="aam-sections">
            {showAll &&
              directory.agentItems.length > 0 &&
              renderGroup(
                categories.agent,
                t("onboarding.pickerGroupAgentHint"),
                directory.agentItems,
              )}
            {showAll &&
              directory.standardItems.length > 0 &&
              renderGroup(
                categories.standard,
                t("onboarding.pickerGroupStandardHint"),
                directory.standardItems,
                directory.showCustomBalanceCard,
              )}
            {directory.enterpriseItems.length > 0 && (
              <div className="aam-section-block">
                {renderGroup(
                  categories.enterprise,
                  t("onboarding.pickerGroupEnterpriseHint"),
                  directory.enterpriseItems,
                )}
                {directory.showEnterpriseExtras && (
                  <EnterpriseExtraBanners
                    onSelectOAuth={onSelectOAuthProvider}
                    onOpenManualImap={onOpenManualImap}
                  />
                )}
              </div>
            )}
          </div>
        ) : (
          renderGrid(directory.matched, directory.showCustomBalanceCard)
        )}
      </FadeScroll>
    </section>
  );
}
