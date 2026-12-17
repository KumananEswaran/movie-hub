import {useState} from "react";
import Field from "../ui/Field";

const MAX_LENGTH = 1000;

const ReviewForm = ({label, submitLabel, initialText = "", onSubmit, onCancel}) => {
  const [text, setText] = useState(initialText);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");

  const submit = async (e) => {
    e.preventDefault();
    setSaving(true);
    setError("");
    try {
      await onSubmit(text);
    } catch (err) {
      setError(err.response?.data?.error ?? "Could not save your review");
      setSaving(false);
    }
  };

  return (
    <form onSubmit={submit}>
      {error && <p className="notice notice-error">{error}</p>}
      <Field
        label={label}
        as="textarea"
        rows={4}
        maxLength={MAX_LENGTH}
        value={text}
        onChange={(e) => setText(e.target.value)}
        required
      />
      <div className="row">
        <button type="submit" className="btn btn-primary" disabled={saving || !text.trim()}>
          {saving ? "Saving…" : submitLabel}
        </button>
        {onCancel && (
          <button type="button" className="btn" onClick={onCancel}>
            Cancel
          </button>
        )}
        <span className="count muted">
          {text.length} / {MAX_LENGTH}
        </span>
      </div>
    </form>
  );
};

export default ReviewForm;
