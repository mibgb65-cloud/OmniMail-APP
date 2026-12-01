import type { MailItem } from "../types/mail";

export function mergeMailOtp(previous: MailItem[], incoming: MailItem[]) {
  // 入库事件和查询可以交错；较早启动的查询不能抹掉刚到的验证码。
  const known = new Map(
    previous.filter((mail) => mail.otp).map((mail) => [mail.id, mail.otp]),
  );
  if (!known.size) return incoming;
  return incoming.map((mail) =>
    !mail.otp && known.has(mail.id)
      ? { ...mail, otp: known.get(mail.id) }
      : mail,
  );
}
