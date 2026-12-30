import { OmniUploadButton } from "./omni/OmniUploadButton";

export function AgentUploadButtons({ disabled }: { disabled?: boolean }) {
  return (
    <>
      <OmniUploadButton disabled={disabled} />
      <OmniUploadButton kind="image" disabled={disabled} />
    </>
  );
}
