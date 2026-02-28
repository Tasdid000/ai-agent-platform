
package memory

type Store interface {
    Save(input, output string) error
    Search(query string) ([]string, error)
}
