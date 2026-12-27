package main

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"os"
	"strings"
)
type DB struct {
	data    map[string]string
	walFile *os.File
}

func (db *DB) cmdGet(args []string) {
	if len(args) != 2 {
		fmt.Fprint(os.Stderr, "Expected exactly 1 argument for GET command\n")
		return
	}
	key := args[1]
	value, ok := db.data[key]
	if !ok {
		fmt.Printf("No value found for GET %s\n", key)
	} else {
		fmt.Printf("GET %s returned: %s\n", key, value)
	}
}

/*
func -> Method Declaration
db *DB -> Pointer Receiver
cmdPut -> Method Name 
args []string -> slice of string
error -> Return type

? Now what is error in go
-> Builtin interface type
ijnterfaces describes a gorup of methods that type must provided

example builtin error interface 
____________________________
EXAMPLE : 

type error interfac {
	Error() string
}
____________________________

For now , Understand that an error value can contain informative about what went wrong
in Go, you can return more informative value 

[ in c++ error only return exceptions in form of return true or return false]

____________________________

func insert(key string, value string) error {
    if somethingWentWrong {
        return errors.New("Insertion failed")
    }

    return nil
}
____________________________
return value  meaning
nil			  No error
Non-nill	  Operation Failed

Now question come in mind that why need to return errors
becase PUT intrects with os and persistent storage 

Several thing can go wrong:
file might be closed
disk might be full
file write might fail
Synchronizing file might fail

KarmaDB must communicate these failures to main()
____________________________
DOUBT

here where error come in part 
which we declare in 
func(db *DB) cmdPut(args []string) error
https://chatgpt.com/s/t_6b2be393e4108191a2fd408a3674e699

____________________________

*/
func(db *DB) cmdPut(args []string) error {
	if len(args) !=3 {
		return errors.New("Expected exactly 2 argument for PUT command\n")
	}
	key := args[1]
	value := args[2]
	if err := db.writeToWal(key,value); err != nil{
		return errors.New("Something went wrong")
	}
	db.data[key] = value
	return nil
/*
	
Write also as 
____________________________

err := db.writeToWal(key, value)

if err != nil {
    return errors.New("Something went wrong")
}
____________________________

db.writeToWal("name", "Preet")
attempts to append this record: PUT name Preet
The actual method also calls Sync() before returning success.

when return is non-nil 
This is intentional: SaarDB must not apply a write to its 
in-memory state when logging that write has reported failure.


Question : but what if when progem write put name preet 
           into wal and at that time crash happen
https://chatgpt.com/s/t_6b2cf8b9dcac8191b3ad389f5dfde711
*/
	
}

func (db *DB) writeToWal(key, value string) error {
	if _, err := db.walFile.WriteString(fmt.Sprintf("PUT %s %s\n",key, value)); err != nil {
		slog.Error("WAL_WRITE_FAILED", map[string]interface{}{
			"error": err.Error(),
		})
		return err
	// correction of slog. as chatgpt :  https://chatgpt.com/s/t_6b2ffbc97c58819198e3cf56db235fd5

	}
	return db.walFile.Sync()
	/*
	Q. -> is this means write from cache page to Wal.log file ? 
		  https://chatgpt.com/s/t_6b30072c85d081918c4f7e029f562209 
	Q. -> can you explain e why we need slog 
for error show we only print
	      https://chatgpt.com/s/t_6b300956e2e08191b658a40c3531dd3e

	fmt.Printf() : print formated text
	fmt.Sprintf() : Returns formatted text as a string

	_,err 
	The standard Go method has the following signature:
	func (f *File) WriteString(s string) (n int, err error)
	n - number of byte written 
	err - error if operation fails

	_ is known as blank identifier (it discard a value taat we do not need)

	*/
}

func buildDatabaseFromWal() (*DB, error) {
	data := make(map[string]string)
	file, err := os.OpenFile("wal.log", os.O_APPEND|os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		slog.Error("WAL_FILE_OPEN_FAILED", map[string]interface{}{
			"error": err.Error(),
		})
		return nil, err
	}
	scanner := bufio.NewScanner(file)

	db := &DB{
		data:    data,
		walFile: file,
	}
	for scanner.Scan() {
		line := scanner.Text()
		args := strings.Split(line, " ")
		if len(args) != 3 {
			return nil, errors.New("Expected exactly 2 arguments for PUT command\n")
		}
		key := args[1]
		value := args[2]
		db.data[key] = value
	}
	return db, nil
}

func main() {
	db, err := buildDatabaseFromWal()
	if err != nil {
		log.Fatal("Error while setting up DB")
	}
	defer db.walFile.Close()
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Text()
		args := strings.Split(line, " ")
		cmd := args[0]
		breakLoop := false
		switch cmd {
		case "GET":
			db.cmdGet(args)
		case "PUT":
			err := db.cmdPut(args)
			if err != nil {
				fmt.Printf("Error while performing PUT operation: '%s'\n", err.Error())
			} else {
				fmt.Println("PUT operation performed successfully")
			}
		case "EXIT":
			breakLoop = true
		}
		if breakLoop {
			break
		}
	}
}

