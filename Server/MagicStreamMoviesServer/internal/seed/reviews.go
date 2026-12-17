package seed

// Tier 0 is the best ranking, 1 the next, and so on.
type sampleReview struct {
	tier int
	text string
}

var sampleReviews = map[int]sampleReview{
	27205:  {0, "A heist inside dreams that stays clear while getting stranger. Superb."},
	157336: {0, "Huge in scale, yet the father and daughter story is what stays with you."},
	155:    {0, "Tense from the first scene, with an unforgettable villain."},
	603:    {0, "Fresh ideas and action that still looks sharp."},
	680:    {1, "Great dialogue and a playful structure, though some stretches drag."},
	13:     {1, "Warm and funny, if a little too neat about history."},
	550:    {1, "Bold and unsettling. The ending will split a room."},
	129:    {0, "Every frame is full of imagination. Wonderful at any age."},
	862:    {1, "Quick, funny and kind. The early animation shows its age."},
	496243: {0, "Starts as comedy and turns into something sharp and shocking."},
	120:    {0, "A patient, generous start to a great journey."},
	238:    {0, "Quiet, controlled and gripping all the way through."},
	597:    {2, "Spectacular second half, but the romance is thin."},
	105:    {1, "Tightly written and endlessly rewatchable."},
	8587:   {1, "Great songs and real emotion, with a rushed final act."},
	244786: {0, "A music lesson that feels like a thriller."},
	324857: {0, "Inventive animation with a lot of heart."},
	419430: {1, "Clever horror that keeps tightening."},
	313369: {2, "Lovely music and colour, though the middle loses pace."},
	14160:  {1, "The opening is extraordinary; the adventure after it is merely good."},
}
