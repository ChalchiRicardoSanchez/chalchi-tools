//go:build !darwin

package safecopy

func OpenRoot(string) (*Root, error)              { return nil, NotSupported }
func (*Root) Inspect(string) (Observation, error) { return Observation{}, NotSupported }
func (*Root) Revalidate() (Observation, error)    { return Observation{}, NotSupported }
func (*Root) Close() error                        { return NotSupported }
