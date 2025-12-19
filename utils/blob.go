package utils

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
)

func check(e error) {
	if e != nil {
		log.Fatalf("The error %s occurred", e)
	}
}

type GitBlob struct {
	format, blobData []byte
}

func (gitBlob *GitBlob) serialize() []byte {
	return gitBlob.blobData
}

func (gitBlob *GitBlob) deserialize(data []byte) {
	gitBlob.blobData = data
}

func object_write(obj *GitBlob, repo *GitRepository) string {
	data := obj.serialize()
	strlenInBytes := []byte(strconv.Itoa(len(data)))

	// Potential source of error
	/*
		result contains:
			- obj.fmt: blob
			- space in bytes
			- length of string content of the data
			- null byte
			- actual data
	*/
	result := append([]byte{}, obj.format...)
	result = append(result, ' ')
	result = append(result, strlenInBytes...)
	result = append(result, '\x00')
	result = append(result, data...)

	sha := sha256.Sum256(result)
	hexString := fmt.Sprintf("%x", sha)

	var buffer bytes.Buffer

	writer := zlib.NewWriter(&buffer)
	writer.Write(result)
	writer.Close()

	if repo != nil {
		path, err := repo_file(repo, true, "objects", hexString[0:2], hexString[2:])
		check(err)
		_, err = os.Stat(path)
		if os.IsNotExist(err) {
			file, err := os.Create(path)
			check(err)
			file.Write(buffer.Bytes())
			file.Close()
		}
	}

	return hexString
}

func read_blob_object(repo *GitRepository, hexString string) *GitBlob {
	path, err := repo_file(repo, false, "objects", hexString[0:2], hexString[2:])
	check(err)

	fileContent, err := os.ReadFile(path)
	check(err)

	buffer := bytes.NewBuffer(fileContent)

	reader, err := zlib.NewReader(buffer)
	check(err)
	reader.Close()
	
	byteFileContent, err := io.ReadAll(reader)
	spaceByte := bytes.Index(byteFileContent, []byte{' '})
	nullByte := bytes.Index(byteFileContent, []byte{'\x00'})

	check(err)
	if spaceByte == -1 {
		log.Fatalf("Space byte not found")
	}
	objectType := string(byteFileContent[:spaceByte])

	// dataByteIndex := nullByte - spaceByte
	dataByte := byteFileContent[spaceByte+1:nullByte]
	lenOfDataByte, err := strconv.Atoi(string(dataByte))
	check(err)

	if lenOfDataByte != len(byteFileContent)-nullByte-1 {
		log.Fatalf("Malformed object %s: bad length", hexString)
	}

	if objectType != "blob" {
		log.Fatalf("Object type is not blob, got %s instead", objectType)
	}

	data := byteFileContent[nullByte+1:]
	return &GitBlob{
		bytes.NewBufferString("blob").Bytes(),
		data,
	}
}

func object_find(repo *GitRepository, name string, format []byte, follow bool) string {
	return name
}

func cat_file(repo *GitRepository, format []byte, obj string) {
	string_value := object_find(repo, obj, format, true)
	object := read_blob_object(repo, string_value)
	fmt.Printf("%s", string(object.serialize()))
}

func Cmd_cat_file(args ...string) {
	repo, _ := repo_find(".", true)
	cat_file(repo, bytes.NewBufferString(args[0]).Bytes(), args[1])
}

func object_hash(fileInfo []byte, format []byte, repo *GitRepository) string {
	object := &GitBlob{
		blobData: fileInfo,
		format:   format,
	}
	return object_write(object, repo)

}

func Cmd_hash_object(args ...string) {

	repo, _ := repo_find(".", true)

	fileInfo, err := os.ReadFile(args[1])
	if err != nil {
		log.Fatalf("The error %v occurred", err)
	}
	object_hash(fileInfo, bytes.NewBufferString(args[0]).Bytes(), repo)
	// fmt.Println(sha)
}
