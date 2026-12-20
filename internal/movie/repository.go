package movie

// Repository abstracts read access to the movie catalog so the backing store
// (currently JSON) can later be swapped or supplemented (e.g., SQLite).
type Repository interface {
	List() []Movie
	GetByID(id string) (Movie, bool)
	Count() int
}
