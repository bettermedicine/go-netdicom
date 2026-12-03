package dimse_test

import (
	"encoding/binary"
	"testing"

	"github.com/bettermedicine/go-dicom"
	"github.com/bettermedicine/go-dicom/dicomio"
	"github.com/bettermedicine/go-dicom/dicomtag"
	"github.com/bettermedicine/go-netdicom/dimse"
	"github.com/bettermedicine/go-netdicom/sopclass"
)

// readElements decodes a command made of exactly the given elements, so a
// test can leave out fields that Encode would always write.
func readElements(t *testing.T, elems ...*dicom.Element) dimse.Message {
	t.Helper()
	e := dicomio.NewBytesEncoder(binary.LittleEndian, dicomio.ImplicitVR)
	for _, elem := range elems {
		dicom.WriteElement(e, elem)
	}
	if err := e.Error(); err != nil {
		t.Fatal(err)
	}
	d := dicomio.NewBytesDecoder(e.Bytes(), binary.LittleEndian, dicomio.ImplicitVR)
	msg := dimse.ReadMessage(d)
	if err := d.Finish(); err != nil {
		t.Fatalf("decoding failed: %v", err)
	}
	return msg
}

func TestCStoreRspWithoutAffectedSOPUIDs(t *testing.T) {
	msg := readElements(t,
		dicom.MustNewElement(dicomtag.CommandField, uint16(0x8001)),
		dicom.MustNewElement(dicomtag.MessageIDBeingRespondedTo, uint16(7)),
		dicom.MustNewElement(dicomtag.CommandDataSetType, dimse.CommandDataSetTypeNull),
		dicom.MustNewElement(dicomtag.Status, uint16(dimse.StatusSuccess)),
	)
	rsp, ok := msg.(*dimse.CStoreRsp)
	if !ok {
		t.Fatalf("got %T, want *dimse.CStoreRsp", msg)
	}
	if rsp.MessageIDBeingRespondedTo != 7 || rsp.Status.Status != dimse.StatusSuccess {
		t.Errorf("got %v", rsp)
	}
	if rsp.AffectedSOPClassUID != "" || rsp.AffectedSOPInstanceUID != "" {
		t.Errorf("absent UIDs decoded as %q, %q", rsp.AffectedSOPClassUID, rsp.AffectedSOPInstanceUID)
	}
}

func TestCEchoRqAffectedSOPClassUIDIsOptional(t *testing.T) {
	tests := []struct {
		name string
		uid  []*dicom.Element
		want string
	}{
		{name: "present", uid: []*dicom.Element{dicom.MustNewElement(dicomtag.AffectedSOPClassUID, sopclass.VerificationClasses[0])}, want: sopclass.VerificationClasses[0]},
		{name: "absent", want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			elems := append([]*dicom.Element{
				dicom.MustNewElement(dicomtag.CommandField, uint16(0x30)),
				dicom.MustNewElement(dicomtag.MessageID, uint16(9)),
				dicom.MustNewElement(dicomtag.CommandDataSetType, dimse.CommandDataSetTypeNull),
			}, tt.uid...)
			rq, ok := readElements(t, elems...).(*dimse.CEchoRq)
			if !ok {
				t.Fatal("not a *dimse.CEchoRq")
			}
			if rq.MessageID != 9 || rq.AffectedSOPClassUID != tt.want {
				t.Errorf("got %v with AffectedSOPClassUID %q, want %q", rq, rq.AffectedSOPClassUID, tt.want)
			}
		})
	}
}
