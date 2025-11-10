package httprouter

import "strings"

func preparePath(path string) string {
	return "/" + strings.Trim(path, "/")
}

func isStaticPath(path string) bool {
	return strings.Contains(path, "/:")
}

func isWildcard(pathSegment string) bool {
	return pathSegment == "*"
}

func checkIfPathParam(pathSegment string) (string, bool) {
	if !strings.HasPrefix(pathSegment, ":") {
		return "", false
	}
	return pathSegment[1:], true
}

// func pathMatch(rootSegment *PathSegment, path string, method string) (*MatchResult, bool) {

// 	path = strings.TrimPrefix(path, "/")

// 	pathSegments := strings.Split(path, "/")
// 	pathParamsBag := make(ParamsBag)
// 	currentSegment := rootSegment

// 	// loop here

// 	for {

// 		// check if wildcard params matching
// 		if len(currentSegment.nextPathParams) > len(pathSegments) {
// 			return nil, false
// 		}

// 		// extract params
// 		for ix, param := range currentSegment.nextPathParams {
// 			pathParamsBag[param] = pathSegments[ix]
// 		}

// 		// slice to remove params
// 		pathSegments = pathSegments[len(currentSegment.nextPathParams):]

// 		if len(pathSegments) == 0 {
// 			break
// 		} else {
// 			nextSegment, found := currentSegment.subtree[pathSegments[0]]
// 			if !found {
// 				return nil, false
// 			}

// 			currentSegment = nextSegment
// 		}
// 	}

// 	// match method
// 	methodSegment, found := currentSegment.subtree[method]
// 	if !found {
// 		return nil, false
// 	}

// 	result := &MatchResult{
// 		PathParams: pathParamsBag,
// 		Handler:    methodSegment.handler,
// 	}

// 	return result, true
// }
