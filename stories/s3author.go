package stories

import (
	"errors"
	"fmt"
	"io/ioutil"
	"strconv"
	"text/template"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/service/s3"
)

type s3Author struct {
}

func (s3Author) Upload(_ *Story, _, _ string) (*Story, error) {
	return &Story{}, errors.New(
		"uploading doesn't make sense for S3-backed stories")
}

//revive:disable-next-line:cognitive-complexity
func (s3Author) Funcs(s *Story) (template.FuncMap, error) {
	funcMap := template.FuncMap{}

	s3InfoIface, ok := s.Data["s3"]
	if !ok {
		return funcMap, errors.New("no S3 section in YAML")
	}
	s3InfoRaw, ok := s3InfoIface.(map[any]any)
	if !ok {
		return funcMap, errors.New(
			"s3 section is not a map of strings to strings")
	}

	s3Info := make(map[string]string)
	for key, value := range s3InfoRaw {
		sKey, ok := key.(string)
		if !ok {
			return funcMap, fmt.Errorf("s3 key not a string: %s", key)
		}
		sValue, ok := value.(string)
		if !ok {
			return funcMap, fmt.Errorf("s3 value not a string: key %s", key)
		}
		s3Info[sKey] = sValue
	}

	chunksIface, ok := s.Data["chunks"]
	if !ok {
		return funcMap, errors.New("chunks not defined")
	}
	chunks, err := ifaceToStringSlice(chunksIface)
	if err != nil {
		return funcMap, err
	}

	for _, name := range chunks {
		funcMap[name] = s3Randomizer(s3Info, name)
	}
	return funcMap, nil
}

//revive:disable-next-line:line-length-limit
//revive:disable-next-line:cognitive-complexity
func s3Randomizer(s3Info map[string]string, chunk string) func() (string, error) {
	return func() (string, error) {
		bucket, ok := s3Info["bucket"]
		if !ok {
			return "", errors.New("no bucket in config")
		}
		prefix, ok := s3Info["prefix"]
		if !ok {
			return "", errors.New("no prefix in config")
		}

		client := s3Session.Client()

		maxObj, err := client.GetObject(&s3.GetObjectInput{
			Bucket: aws.String(bucket),
			Key:    aws.String(fmt.Sprintf("%s/%s/max", prefix, chunk)),
		})
		if err != nil {
			return "", err
		}

		maxStr, err := ioutil.ReadAll(maxObj.Body)
		if err != nil {
			return "", err
		}
		m, err := strconv.Atoi(string(maxStr))
		if err != nil {
			return "", err
		}

		random, err := getRand(m)
		if err != nil {
			return "", err
		}
		key := makeS3Key(prefix, chunk, random)

		resultObj, err := client.GetObject(&s3.GetObjectInput{
			Bucket: aws.String(bucket),
			Key:    aws.String(key),
		})
		if err != nil {
			return "", err
		}

		result, err := ioutil.ReadAll(resultObj.Body)
		if err != nil {
			return "", err
		}
		return string(result), nil
	}
}
