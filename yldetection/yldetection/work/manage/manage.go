package manage

func (m *MangeT) GetUsedCount() int {
	return int(m.Camera.Num)
}

func (m *MangeT) GetIndex() int {
	return int(m.Camera.ID - 1)
}

func (m *MangeT) GetRtspUrl() string {
	return m.Camera.StreamUrl
}
