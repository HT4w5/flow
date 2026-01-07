package flow

type Flow[T any] struct {
	entry Node[T]
}

func (f *Flow[T]) Process(target *T) error {
	err := f.entry.Process(target)
	if err != nil {
		if err == ErrExit {
			return nil
		}
		return err
	}
	return nil
}
