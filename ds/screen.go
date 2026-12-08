package ds

func Screen(name string) {
	client := New()
	client.sendPatch(client.getLastIDs(), "screen", UiV5{Screen: name})
}
