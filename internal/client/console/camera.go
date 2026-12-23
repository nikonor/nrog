package console

func CameraY(playerY, mapH, viewH int) int {
	if mapH <= viewH {
		return 0
	}
	cam := max(playerY-viewH/2, 0)
	return min(cam, mapH-viewH)
}
