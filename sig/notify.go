package sig

// Notify wakes the receiver of ch without blocking. ch has a buffer of 1, as New returns it, so a wake that is not
// received yet absorbs the later ones.
func Notify(ch chan<- struct{}) {
	select {
	case ch <- struct{}{}:
	default:
	}
}
