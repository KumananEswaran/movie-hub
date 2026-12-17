const Field = ({label, as: Tag = "input", ...props}) => (
  <label className="field">
    <span>{label}</span>
    <Tag className="input" {...props} />
  </label>
);

export default Field;
