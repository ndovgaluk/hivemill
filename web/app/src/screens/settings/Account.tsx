import { currentHref } from "../../router.ts";
import { btnCls, inputCls, primaryCls, SetForm } from "./parts.tsx";
import { AccountText as T } from "./text.ts";
import { SetField } from "./types.ts";

const F = T.Field;

/** The account block's forms (HM-183): change my password, and stop staying signed in on this browser. */
export function Account({ action, remembered }: { action: string; remembered: boolean }) {
  const back: [string, string] = [F.Back, currentHref()];
  return (
    <div className="space-y-3 border-t pt-2">
      <SetForm signed action={action} hidden={[[SetField.Op, T.Op.Password], back]} label={T.ChangeTitle} className="space-y-2" resetOnSave>
        <h3 className="font-medium">{T.ChangeTitle}</h3>
        <label className="block">
          {T.Current}
          <input name={F.Current} type="password" autoComplete="current-password" className={inputCls} />
        </label>
        <label className="block">
          {T.New}
          <input name={F.Password} type="password" autoComplete="new-password" className={inputCls} />
        </label>
        <button type="submit" className={primaryCls}>
          {T.Change}
        </button>
      </SetForm>
      {remembered ? (
        <SetForm signed action={action} hidden={[[SetField.Op, T.Op.Forget], back]} className="space-y-1">
          <p>{T.Remembered}</p>
          <button type="submit" className={btnCls}>
            {T.Forget}
          </button>
        </SetForm>
      ) : (
        <p>{T.NotRemembered}</p>
      )}
    </div>
  );
}
