const GenrePicker = ({label, genres, selected, onChange}) => {
  const ids = selected.map((g) => g.genre_id);
  const toggle = (genre) =>
    onChange(
      ids.includes(genre.genre_id)
        ? selected.filter((g) => g.genre_id !== genre.genre_id)
        : [...selected, genre],
    );

  return (
    <fieldset>
      <legend>{label}</legend>
      <div className="chips">
        {genres.map((genre) => (
          <label key={genre.genre_id} className="chip">
            <input
              type="checkbox"
              checked={ids.includes(genre.genre_id)}
              onChange={() => toggle(genre)}
            />
            {genre.genre_name}
          </label>
        ))}
      </div>
    </fieldset>
  );
};

export default GenrePicker;
