package preprocess

import "image"

// Process runs the full preparation pipeline over a decoded image: detect the
// source-code region, crop it with padding, enhance, then upscale. It returns
// the prepared image plus metadata describing what happened.
//
// If detection fails or produces no credible region, Process returns a nil
// image with Meta.Fallback set and a reason, so the caller can keep using the
// original image instead. Preprocessing is therefore an optimisation, never a
// single point of failure.
func Process(img image.Image, cfg Config) (image.Image, Meta, error) {
	cfg = cfg.normalized()
	meta := Meta{Scale: cfg.Scale, Padding: cfg.Padding, Enhance: cfg.Enhance}

	// Cropping disabled: prepare the whole image (scale/enhance still apply).
	if !cfg.Enabled {
		out := Enhance(img, cfg.Enhance)
		out = Scale(out, cfg.Scale)
		meta.Width, meta.Height = dims(out)
		return out, meta, nil
	}

	regions := Detect(img)
	meta.Candidates = len(regions)
	if len(regions) == 0 {
		meta.Fallback = true
		meta.Reason = "no source-code region detected"
		return nil, meta, nil
	}

	best := regions[0]
	meta.Detected = true
	meta.Region = best

	out := Crop(img, best, cfg.Padding)
	out = Enhance(out, cfg.Enhance)
	out = Scale(out, cfg.Scale)
	meta.Width, meta.Height = dims(out)
	return out, meta, nil
}
