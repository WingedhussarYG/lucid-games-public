/** Safe, bounded diagnostics; never include save contents or player/account data. */
export class SaveValidationError extends Error {
 readonly section:string;
 constructor(message:string,section:string){super(message);this.name='SaveValidationError';this.section=section;}
}
