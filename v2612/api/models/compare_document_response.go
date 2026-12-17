/*
 * --------------------------------------------------------------------------------
 * <copyright company="Aspose" file="compare_document_response.go">
 *   Copyright (c) 2026 Aspose.Words for Cloud
 * </copyright>
 * <summary>
 *   Permission is hereby granted, free of charge, to any person obtaining a copy
 *  of this software and associated documentation files (the "Software"), to deal
 *  in the Software without restriction, including without limitation the rights
 *  to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
 *  copies of the Software, and to permit persons to whom the Software is
 *  furnished to do so, subject to the following conditions:
 * 
 *  The above copyright notice and this permission notice shall be included in all
 *  copies or substantial portions of the Software.
 * 
 *  THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
 *  IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
 *  FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
 *  AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
 *  LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
 *  OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
 *  SOFTWARE.
 * </summary>
 * --------------------------------------------------------------------------------
 */

package models

import (
    "errors"
)

// The REST response with a description of the document produced by the comparison.

type ICompareDocumentResponse interface {
    IsCompareDocumentResponse() bool
    Initialize()
    Deserialize(json map[string]interface{})
    CollectFilesContent(resultFilesContent []FileReference) []FileReference
    Validate() error
    GetRequestId() *string
    SetRequestId(value *string)
    GetDocument() IDocument
    SetDocument(value IDocument)
    GetRevisionsCount() *int32
    SetRevisionsCount(value *int32)
}

type CompareDocumentResponse struct {
    // The REST response with a description of the document produced by the comparison.
    RequestId *string `json:"RequestId,omitempty"`

    // The REST response with a description of the document produced by the comparison.
    Document IDocument `json:"Document,omitempty"`

    // The REST response with a description of the document produced by the comparison.
    RevisionsCount *int32 `json:"RevisionsCount,omitempty"`
}

func (CompareDocumentResponse) IsCompareDocumentResponse() bool {
    return true
}

func (CompareDocumentResponse) IsDocumentResponse() bool {
    return true
}

func (CompareDocumentResponse) IsWordsResponse() bool {
    return true
}

func (obj *CompareDocumentResponse) Initialize() {
    if (obj.Document != nil) {
        obj.Document.Initialize()
    }


}

func (obj *CompareDocumentResponse) Deserialize(json map[string]interface{}) {
    if jsonValue, exists := json["RequestId"]; exists {
        if parsedValue, valid := jsonValue.(string); valid {
            obj.RequestId = &parsedValue
        }

    } else if jsonValue, exists := json["requestId"]; exists {
        if parsedValue, valid := jsonValue.(string); valid {
            obj.RequestId = &parsedValue
        }

    }

    if jsonValue, exists := json["Document"]; exists {
        if parsedValue, valid := jsonValue.(map[string]interface{}); valid {
            var modelInstance IDocument = new(Document)
            modelInstance.Deserialize(parsedValue)
            obj.Document = modelInstance
        }

    } else if jsonValue, exists := json["document"]; exists {
        if parsedValue, valid := jsonValue.(map[string]interface{}); valid {
            var modelInstance IDocument = new(Document)
            modelInstance.Deserialize(parsedValue)
            obj.Document = modelInstance
        }

    }

    if jsonValue, exists := json["RevisionsCount"]; exists {
        if parsedValue, valid := jsonValue.(float64); valid {
            obj.RevisionsCount = new(int32)
            *obj.RevisionsCount = int32(parsedValue)
        }

    } else if jsonValue, exists := json["revisionsCount"]; exists {
        if parsedValue, valid := jsonValue.(float64); valid {
            obj.RevisionsCount = new(int32)
            *obj.RevisionsCount = int32(parsedValue)
        }

    }
}

func (obj *CompareDocumentResponse) CollectFilesContent(resultFilesContent []FileReference) []FileReference {
    return resultFilesContent
}

func (obj *CompareDocumentResponse) Validate() error {
    if obj == nil {
        return errors.New("Invalid object.")
    }

    if obj.RevisionsCount == nil {
        return errors.New("Property RevisionsCount in CompareDocumentResponse is required.")
    }
    if obj.Document != nil {
        if err := obj.Document.Validate(); err != nil {
            return err
        }
    }

    return nil;
}

func (obj *CompareDocumentResponse) GetRequestId() *string {
    return obj.RequestId
}

func (obj *CompareDocumentResponse) SetRequestId(value *string) {
    obj.RequestId = value
}

func (obj *CompareDocumentResponse) GetDocument() IDocument {
    return obj.Document
}

func (obj *CompareDocumentResponse) SetDocument(value IDocument) {
    obj.Document = value
}

func (obj *CompareDocumentResponse) GetRevisionsCount() *int32 {
    return obj.RevisionsCount
}

func (obj *CompareDocumentResponse) SetRevisionsCount(value *int32) {
    obj.RevisionsCount = value
}

