package protocol

func (g *GeneralInfo) IsNoArea(width, height float64) bool {
	var ret bool = false
	if len(g.Box) < 4 {
		return ret
	}
	if width == 0 || height == 0 {
		return ret
	}
	if g.Box[0] < (width * 0.05) {
		ret = true
		return ret
	}
	if g.Box[2] > (width * 0.95) {
		ret = true
		return ret
	}
	if g.Box[1] < (height * 0.05) {
		ret = true
		return ret
	}
	if g.Box[3] > (height * 0.95) {
		ret = true
		return ret
	}

	centrepoint_X := (g.Box[0] + g.Box[2]) / 2
	centrepoint_Y := (g.Box[1] + g.Box[3]) / 2

	if centrepoint_X < 0.05*width || centrepoint_X > 0.95*width {
		ret = true
		return ret
	}
	if centrepoint_Y < 0.1*height || centrepoint_Y > 0.9*height {
		ret = true
		return ret
	}

	return ret
}

func (p *PoseResults) IsNoArea(width, height float64) bool {
	var ret bool = false
	if len(p.Box) < 4 {
		return ret
	}
	if width == 0 || height == 0 {
		return ret
	}
	centrepoint_X := (p.Box[0] + p.Box[2]) / 2
	centrepoint_Y := (p.Box[1] + p.Box[3]) / 2

	if centrepoint_X < 0.05*width || centrepoint_X > 0.95*width {
		ret = true
		return ret
	}
	if centrepoint_Y < 0.1*height || centrepoint_Y > 0.9*height {
		ret = true
		return ret
	}

	return ret
}
