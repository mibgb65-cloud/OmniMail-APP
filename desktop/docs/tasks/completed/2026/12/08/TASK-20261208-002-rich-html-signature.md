# TASK-20261208-002锛氶偖浠剁鍚嶆敮鎸佸瘜鏂囨湰涓?HTML锛圛ssue #102锛?
- **鐘舵€?*锛欳ompleted
- **鏃ユ湡**锛?026-12-08
- **鍏宠仈 Issue**锛歔#102 閭欢绛惧悕鏀寔瀵屾枃鏈垨鑰卙tml](https://github.com/mibgb65-cloud/OmniMail-APP/issues/102)
- **鍒嗘敮 / Worktree**锛歚feat/issue-102-rich-html-signature`锛坄E:\go\new\OmniMail-APP-issue-102`锛屽熀浜?`origin/dev`锛?- **鎻愪氦鐘舵€?*锛氶殢鏈垎鏀彁浜ゅ苟鍚?`dev` 鍙戣捣 PR锛堝叧鑱?`Closes #102`锛?
## 闇€姹備笌鑼冨洿锛圥0 + P1b锛?
1. **P0锛氬瘜鏂囨湰涓?HTML 绛惧悕瀹屾暣闂幆**
   - SQLite 杩佺Щ v22 鏂板 `accounts.signature_html` 瀛楁锛屼繚鐣?`accounts.signature` 瀛樻斁绾枃鏈檷绾х増鏈紝鍏煎宸叉湁绾枃鏈鍚嶃€?   - 鍚庣鏂板 `security.SanitizeSignatureHTML` 涓?`security.SignatureHTMLToPlainText`锛屽湪 `accounts.Update` 杈圭晫寮哄埗鎵ц鐧藉悕鍗曟竻娲楀苟鑷姩鍚屾绾枃鏈檷绾у瓧娈点€?   - 鍚庣 `outbox.CreateDraft` 鍚屾娉ㄥ叆 `BodyHTML`锛坄data-omnimail-signature="1"` 瀹瑰櫒锛変笌 `Body`锛堢函鏂囨湰锛夛紝骞跺湪杞彂妯″紡涓嬪皢绛惧悕缃簬鐢ㄦ埛杈撳叆鍖轰笌鍘熷閭欢寮曠敤涔嬮棿銆?   - 鍓嶇鎵╁睍 `composeRichHtml.ts` 娓呮礂鐧藉悕鍗曪紙鏀寔琛ㄦ牸銆佸畨鍏ㄥ唴鑱旀牱寮忎笌绛惧悕鍧楀唴 `https:` 鍥剧墖锛夛紝姝ｆ枃鏅€氬閾惧浘鐗囦粛淇濇寔鎷︽埅銆?   - 鎶界鍏辩敤 `SignatureEditor`锛堝瘜鏂囨湰缂栬緫 + HTML 婧愮爜 + 瀹炴椂瀹夊叏棰勮锛夛紝缁熶竴鎺ュ叆 `ComposeTab` 涓?`AccountDetailView`锛屽苟淇 `ComposeTab` 淇濆瓨鎸夐挳鍘熷厛鏈皟鐢ㄥ悗绔寔涔呭寲鐨勯棶棰樸€?2. **P1b锛氬垏鍙峰悓姝ョ鍚嶄笌宸ュ叿鏍忎竴閿彃鍒?*
   - 鍐欎俊鍒囨崲鍙戜欢璐﹀彿涓斿紑鍚€岃嚜鍔ㄩ檮鍔犻偖浠剁鍚嶃€嶆椂锛岃嚜鍔ㄦ浛鎹㈡鏂囦腑鐨勭鍚嶅潡涓烘柊璐﹀彿绛惧悕锛堟棤绛惧悕鍒欑Щ闄ゅ師绛惧悕鍧楋級銆?   - 鍐欎俊宸ュ叿鏍忔柊澧炰竴閿彃鍏?绉婚櫎褰撳墠璐﹀彿绛惧悕鎸夐挳锛坄ComposeSignatureButton`锛夈€?
## 瀹為檯鏀瑰姩

- **鍚庣锛圙o锛?*
  - `desktop/internal/storage/signature_html_v22_migration.go`銆乣db.go`銆乣signature_html_v22_migration_test.go`
  - `desktop/internal/security/signature_sanitizer.go`銆乣signature_sanitizer_test.go`
  - `desktop/internal/accounts/types.go`銆乣repo_stats.go`銆乣repo_write.go`銆乣signature.go`銆乣signature_test.go`
  - `desktop/internal/outbox/drafts.go`銆乣drafts_mirror.go`銆乣draft_signature.go`銆乣draft_signature_test.go`
- **鍓嶇锛圧eact + TypeScript锛?*
  - `desktop/frontend/bindings/...`锛堥€氳繃 `wails3 generate bindings` 閲嶆柊鐢熸垚锛?  - `desktop/frontend/src/types/account.ts`銆乣services/accountApi.ts`銆乣services/accountPresetMapper.ts`
  - `desktop/frontend/src/components/compose/composeRichHtml.ts`銆乣composeRichHtmlAttrs.ts`銆乣composeSignature.ts`銆乣ComposeHeaderFields.tsx`銆乣ComposeToolbar.tsx`銆乣ComposeSignatureButton.tsx`
  - `desktop/frontend/src/components/settings/SignatureEditor.tsx`銆乣SignatureRichToolbar.tsx`銆乣SignatureHtmlModePane.tsx`銆乣SignatureImageUrlPopover.tsx`銆乣signatureEditorCommands.ts`銆乣ComposeTab.tsx`銆乣AccountDetailView.tsx`銆乣AccountIdentityFields.tsx`
  - `desktop/frontend/src/styles/signature-editor.css`銆乣src/main.tsx`銆乣src/state/composeDraftHelpers.ts`
  - `desktop/frontend/src/i18n/zh/signatureSettings.ts`銆乣en/signatureSettings.ts`銆乣zh/compose.ts`銆乣en/compose.ts`銆乣zhCN.ts`銆乣enUS.ts`
  - `desktop/frontend/tests/compose-signature.test.mjs`

## 楠岃瘉缁撴灉

- `task bindings`锛氶€氳繃锛堢敓鎴?14 Services / 158 Models锛?- 婧愮爜琛屾暟瑙勮寖妫€鏌ワ細鎵€鏈夋敼鍔ㄤ笌鏂板鎵嬪啓婧愮爜鏂囦欢鍧?鈮?200 琛?- `pnpm format:check`锛氶€氳繃
- `pnpm lint`锛? errors锛堜粎鏈夊凡鏈夋枃浠?`McpSettingsTab.tsx` 1 warning锛?- `pnpm build:dev`锛坄tsc --noEmit && vite build`锛夛細閫氳繃
- `pnpm test`锛歚node --test` 182/182 閫氳繃锛宍vitest` 55 涓祴璇曟枃浠?101/101 閫氳繃
- `gofmt -l .`銆乣go vet ./...`銆乣go test ./...`銆乣go build`锛氬叏閮ㄩ€氳繃

## 鏈獙璇佷簨椤?
- 鏈疄闄呭惎鍔ㄦ闈㈢獥鍙ｆ墽琛屾墜宸ョ晫闈氦浜掗獙鏀讹紙鎸変粨搴撹鑼冧笉鑷姩鍚姩搴旂敤锛夈€?- 鏈寘鍚?P1a锛堟湰鍦颁笂浼犵鍚嶅浘鐗囨寔涔呭寲鐨勭嫭绔?`account_signature_images` 琛紝褰撳墠绛惧悕鍥剧墖閫氳繃 `https://` URL 鎴栧壀璐存澘瀹夊叏鏍呮牸鍥剧墖鏀寔锛夈€?