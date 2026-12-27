package httpapi

import (
	"fmt"

	maa "github.com/MaaXYZ/maa-framework-go/v4"
)

const maxDisplayDimension = 8192

func validDisplayDimension(n int32) bool {
	return n >= 1 && n <= maxDisplayDimension
}

// displayOptions uses the same mutually exclusive fields for PI imports and manual connections.
type displayOptions struct {
	ShortSide *int32  `json:"display_short_side,omitempty" example:"720"` // Target short side in pixels (1-8192).
	LongSide  *int32  `json:"display_long_side,omitempty" example:"1280"` // Target long side in pixels (1-8192).
	Expand    []int32 `json:"display_expand,omitempty"`                   // Target width and height; exactly two values (1-8192 each).
	Raw       bool    `json:"display_raw,omitempty"`                      // Use the raw screenshot size.
}

func (d displayOptions) screenshotOption() (maa.ScreenshotOption, error) {
	modes := 0
	for _, enabled := range []bool{d.ShortSide != nil, d.LongSide != nil, d.Expand != nil, d.Raw} {
		if enabled {
			modes++
		}
	}
	if modes > 1 {
		return nil, fmt.Errorf("screenshot scaling modes are mutually exclusive")
	}
	switch {
	case d.ShortSide != nil:
		if !validDisplayDimension(*d.ShortSide) {
			return nil, fmt.Errorf("display_short_side must be between 1 and %d", maxDisplayDimension)
		}
		return maa.WithScreenshotTargetShortSide(*d.ShortSide), nil
	case d.LongSide != nil:
		if !validDisplayDimension(*d.LongSide) {
			return nil, fmt.Errorf("display_long_side must be between 1 and %d", maxDisplayDimension)
		}
		return maa.WithScreenshotTargetLongSide(*d.LongSide), nil
	case d.Expand != nil:
		if len(d.Expand) != 2 || !validDisplayDimension(d.Expand[0]) || !validDisplayDimension(d.Expand[1]) {
			return nil, fmt.Errorf("display_expand requires a width and height between 1 and %d", maxDisplayDimension)
		}
		return maa.WithScreenshotTargetExpand(d.Expand[0], d.Expand[1]), nil
	case d.Raw:
		return maa.WithScreenshotUseRawSize(true), nil
	default:
		return nil, nil
	}
}
