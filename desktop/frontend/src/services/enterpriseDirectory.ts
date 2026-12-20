import * as ContactService from "../../bindings/omnimail/services/contactservice";
export type {
  Directory,
  Member,
} from "../../bindings/omnimail/internal/contacts/enterprise/models";

export const enterpriseDirectory = {
  load: ContactService.GetEnterpriseDirectory,
  sync: ContactService.SyncEnterpriseDirectory,
  suggest: ContactService.SuggestEnterpriseRecipients,
};
