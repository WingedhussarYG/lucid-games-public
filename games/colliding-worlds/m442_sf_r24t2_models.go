package main

var (
	r24t2Sand  = hexc(0xc4ad84)
	r24t2Ochre = hexc(0xa8885a)
	r24t2Helm  = hexc(0xb39466)
	r24t2VehO  = hexc(0xb08f5c)
	r24t2VehW  = hexc(0xdcd2ba)
	r24t2Lens  = hexc(0x70d8ff)
)

const (
	r24t2WNone = iota
	r24t2WPulse
	r24t2WCarbine
	r24t2WRail
)

var r24t2Pairs = [][2]RGB{
	{hwiIGVeh, r24t2VehO},
	{hwiIGCream, r24t2VehW},
}
