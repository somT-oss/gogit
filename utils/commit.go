package utils

// import (
// 	"bytes"
// 	"log"
// 	"os"
// 	"zlib"
// 	"strconv"
// 	""
// )

// type GitCommit struct {
// 	format, kvlm map[string][][]byte
// }

// func (gitCommit *GitCommit) serialize() []byte {
// 	return kvlm_serializer(gitCommit.kvlm)
// }

// func (gitCommit *GitCommit) deserialize(data []byte) {
// 	var localKvlm map[string][][]byte
// 	gitCommit.kvlm = kvlm_parser(data, 0, localKvlm)
// }


// /* You've got this my boy */ 
// func kvlm_parser(raw []byte, start int, dct map[string][][]byte) map[string][][]byte {
// 	if dct == nil {
// 		dct = make(map[string][][]byte)
// 	}
// 	space := bytes.Index(raw, []byte{' '})
// 	newline := bytes.Index(raw, []byte{'\n'})

// 	if (space < 0) || (newline < space) { 
// 		dct[""] = [][]byte{raw[start+1:]}
// 		return dct
// 	}
// 	key := raw[start:space]
// 	end := start
// 	for {
// 		end = bytes.Index(raw, []byte{'\n'}) + end + 1
// 		if int(raw[end + 1]) != int(' ') {
// 			break
// 		}
// 	}
// 	value := bytes.Replace(raw[space+1:end], []byte{'\n'}, []byte{'\n'}, 1)
	
// 	// check if the key exists
// 	_, ok := dct[string(key)]
// 	if ok {
// 		// if it does, append the value to the list of values of that key
// 		dct[string(key)] = append(dct[string(key)], value)
// 	} else {
// 		// if it's not there create a new key and add the value
// 		dct[string(key)] = [][]byte{value}
// 	}
	
// 	return kvlm_parser(raw, end+1, dct)
// }

// func read_commit_object(repo *GitRepository, hexString string) *GitCommit {
// 	path, err := repo_file(repo, false, "objects", hexString[0:2], hexString[2:])
// 	check(err)

// 	fileContent, err := os.ReadFile(path)
// 	check(err)

// 	buffer := bytes.NewBuffer(fileContent)

// 	reader, err := zlib.NewReader(buffer)
// 	check(err)
// 	reader.Close()
	
// 	byteFileContent, err := io.ReadAll(reader)
// 	spaceByte := bytes.Index(byteFileContent, []byte{' '})
// 	nullByte := bytes.Index(byteFileContent, []byte{'\x00'})

// 	check(err)
// 	if spaceByte == -1 {
// 		log.Fatalf("Space byte not found")
// 	}
// 	objectType := string(byteFileContent[:spaceByte])

// 	// dataByteIndex := nullByte - spaceByte
// 	dataByte := byteFileContent[spaceByte+1:nullByte]
// 	lenOfDataByte, err := strconv.Atoi(string(dataByte))
// 	check(err)

// 	if lenOfDataByte != len(byteFileContent)-nullByte-1 {
// 		log.Fatalf("Malformed object %s: bad length", hexString)
// 	}

// 	if objectType != "blob" {
// 		log.Fatalf("Object type is not blob, got %s instead", objectType)
// 	}

// 	data := byteFileContent[nullByte+1:]
// 	return &GitCommit{
// 		bytes.NewBufferString("commit").Bytes(),
// 		data,
// 	}
// }



// func kvlm_serializer(kvlm map[string][][]byte) []byte {
// 	var res bytes.Buffer
	
// 	for key, _ := range kvlm {
// 		if key == ""{
// 			continue
// 		}
// 		value := kvlm[key]
// 		byteKey := bytes.NewBufferString(key).Bytes()
// 		spaceBytes := []byte{' '}
// 		newLineBytes := []byte{'\n'}

// 		for _, items := range value {
// 			bufferByteItem := bytes.Replace(items, []byte{'\n'}, []byte{'\n', ' '}, 1)
// 			res.Write(byteKey)
// 			res.Write(spaceBytes)
// 			res.Write(bufferByteItem)
// 			res.Write(newLineBytes)
// 		}
// 		res.Write(newLineBytes)

// 		// write the first byte in the byte arr
// 		res.Write(kvlm[""][0])
		
// 	} 
// 	return res.Bytes() 
// }

// func Cmd_log(args... string) {
// 	repo, _ := repo_find(".", true)
// 	log.Println("digraph wyaglog{")
// 	log.Println("  node[shape=rect]")
// 	var seen []string
// 	log_graphviz(repo, object_find(repo, args[0], []byte("blob"), true), seen)
// 	log.Println("}")
// }

// func log_graphviz(repo *GitRepository, sha string, seen []string) {
// 	for _, val := range seen {
// 		if sha == val {
// 			return 
// 		}
// 	}
// 	seen = append(seen, sha)

// 	// commit := object_read(repo, sha)
// 	// message := commit.
// }