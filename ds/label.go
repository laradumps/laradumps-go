package ds

func Label(label string) {
	client := New()
	client.sendPatch(client.getLastIDs(), "label", UiV5{Label: label})
}
